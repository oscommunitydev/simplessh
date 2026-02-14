package ssh

import (
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	gossh "golang.org/x/crypto/ssh"
)

// Session represents an active SSH session
type Session struct {
	ID         string
	ServerID   string
	Client     *gossh.Client
	Session    *gossh.Session
	StdinPipe  io.WriteCloser
	StdoutPipe io.Reader
	StderrPipe io.Reader
	Connected  bool
	mu         sync.Mutex
	keepAlive  *time.Ticker
	done       chan struct{}
	logFile    *os.File
}

// Manager manages multiple SSH sessions
type Manager struct {
	sessions map[string]*Session
	mu       sync.RWMutex
}

// NewManager creates a new SSH manager
func NewManager() *Manager {
	return &Manager{
		sessions: make(map[string]*Session),
	}
}

// ConnectConfig holds SSH connection parameters
type ConnectConfig struct {
	SessionID     string
	ServerID      string
	Host          string
	Port          int
	Username      string
	AuthType      string // "password" or "privatekey"
	Password      string
	KeyPath       string
	KeyPassphrase string
	Timeout       int // seconds
	KeepAlive     int // seconds
	LogFile       string
}

// Connect establishes an SSH connection
func (m *Manager) Connect(config ConnectConfig) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Build SSH auth methods
	var authMethods []gossh.AuthMethod

	switch config.AuthType {
	case "password":
		authMethods = append(authMethods, gossh.Password(config.Password))
		// Also try keyboard-interactive for servers that require it
		authMethods = append(authMethods, gossh.KeyboardInteractive(
			func(user, instruction string, questions []string, echos []bool) ([]string, error) {
				answers := make([]string, len(questions))
				for i := range questions {
					answers[i] = config.Password
				}
				return answers, nil
			},
		))

	case "privatekey":
		key, err := os.ReadFile(config.KeyPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read private key: %w", err)
		}

		var signer gossh.Signer
		if config.KeyPassphrase != "" {
			signer, err = gossh.ParsePrivateKeyWithPassphrase(key, []byte(config.KeyPassphrase))
		} else {
			signer, err = gossh.ParsePrivateKey(key)
		}
		if err != nil {
			return nil, fmt.Errorf("failed to parse private key: %w", err)
		}
		authMethods = append(authMethods, gossh.PublicKeys(signer))
	}

	timeout := time.Duration(config.Timeout) * time.Second
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	sshConfig := &gossh.ClientConfig{
		User:            config.Username,
		Auth:            authMethods,
		Timeout:         timeout,
		HostKeyCallback: gossh.InsecureIgnoreHostKey(), // For simplicity; production should verify
	}

	// Connect
	addr := fmt.Sprintf("%s:%d", config.Host, config.Port)
	client, err := gossh.Dial("tcp", addr, sshConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to %s: %w", addr, err)
	}

	// Create session
	sshSession, err := client.NewSession()
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	// Set up PTY
	modes := gossh.TerminalModes{
		gossh.ECHO:          1,
		gossh.TTY_OP_ISPEED: 14400,
		gossh.TTY_OP_OSPEED: 14400,
	}

	if err := sshSession.RequestPty("xterm-256color", 24, 80, modes); err != nil {
		sshSession.Close()
		client.Close()
		return nil, fmt.Errorf("failed to request PTY: %w", err)
	}

	// Set up pipes
	stdinPipe, err := sshSession.StdinPipe()
	if err != nil {
		sshSession.Close()
		client.Close()
		return nil, fmt.Errorf("failed to get stdin pipe: %w", err)
	}

	stdoutPipe, err := sshSession.StdoutPipe()
	if err != nil {
		sshSession.Close()
		client.Close()
		return nil, fmt.Errorf("failed to get stdout pipe: %w", err)
	}

	stderrPipe, err := sshSession.StderrPipe()
	if err != nil {
		sshSession.Close()
		client.Close()
		return nil, fmt.Errorf("failed to get stderr pipe: %w", err)
	}

	// Start shell
	if err := sshSession.Shell(); err != nil {
		sshSession.Close()
		client.Close()
		return nil, fmt.Errorf("failed to start shell: %w", err)
	}

	session := &Session{
		ID:         config.SessionID,
		ServerID:   config.ServerID,
		Client:     client,
		Session:    sshSession,
		StdinPipe:  stdinPipe,
		StdoutPipe: stdoutPipe,
		StderrPipe: stderrPipe,
		Connected:  true,
		done:       make(chan struct{}),
	}

	// Set up log file
	if config.LogFile != "" {
		logFile, err := os.OpenFile(config.LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
		if err == nil {
			session.logFile = logFile
			logFile.WriteString(fmt.Sprintf("\n=== Session started: %s ===\n", time.Now().Format(time.RFC3339)))
		}
	}

	// Start keep-alive
	if config.KeepAlive > 0 {
		session.keepAlive = time.NewTicker(time.Duration(config.KeepAlive) * time.Second)
		go func() {
			for {
				select {
				case <-session.keepAlive.C:
					_, _, err := client.SendRequest("keepalive@simplessh", true, nil)
					if err != nil {
						session.mu.Lock()
						session.Connected = false
						session.mu.Unlock()
						return
					}
				case <-session.done:
					return
				}
			}
		}()
	}

	m.sessions[config.SessionID] = session
	return session, nil
}

// GetSession returns a session by ID
func (m *Manager) GetSession(sessionID string) (*Session, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	session, exists := m.sessions[sessionID]
	if !exists {
		return nil, fmt.Errorf("session not found: %s", sessionID)
	}
	return session, nil
}

// Write sends data to the SSH session stdin
func (m *Manager) Write(sessionID string, data string) error {
	session, err := m.GetSession(sessionID)
	if err != nil {
		return err
	}

	session.mu.Lock()
	defer session.mu.Unlock()

	if !session.Connected {
		return fmt.Errorf("session is not connected")
	}

	// Decode base64 data
	decoded, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		// If not base64, try writing raw
		_, err = session.StdinPipe.Write([]byte(data))
		return err
	}

	_, err = session.StdinPipe.Write(decoded)
	return err
}

// Read reads data from the SSH session stdout
func (m *Manager) Read(sessionID string) (string, error) {
	session, err := m.GetSession(sessionID)
	if err != nil {
		return "", err
	}

	buf := make([]byte, 32*1024)
	n, err := session.StdoutPipe.Read(buf)
	if err != nil {
		if err == io.EOF {
			session.mu.Lock()
			session.Connected = false
			session.mu.Unlock()
		}
		return "", err
	}

	data := buf[:n]

	// Log if enabled
	if session.logFile != nil {
		session.logFile.Write(data)
	}

	return base64.StdEncoding.EncodeToString(data), nil
}

// Resize resizes the terminal
func (m *Manager) Resize(sessionID string, cols, rows int) error {
	session, err := m.GetSession(sessionID)
	if err != nil {
		return err
	}

	session.mu.Lock()
	defer session.mu.Unlock()

	if !session.Connected {
		return fmt.Errorf("session is not connected")
	}

	return session.Session.WindowChange(rows, cols)
}

// Disconnect closes an SSH session
func (m *Manager) Disconnect(sessionID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	session, exists := m.sessions[sessionID]
	if !exists {
		return nil // Already disconnected
	}

	session.mu.Lock()
	defer session.mu.Unlock()

	if session.keepAlive != nil {
		session.keepAlive.Stop()
	}

	close(session.done)

	if session.logFile != nil {
		session.logFile.WriteString(fmt.Sprintf("\n=== Session ended: %s ===\n", time.Now().Format(time.RFC3339)))
		session.logFile.Close()
	}

	session.Connected = false
	if session.StdinPipe != nil {
		session.StdinPipe.Close()
	}
	if session.Session != nil {
		session.Session.Close()
	}
	if session.Client != nil {
		session.Client.Close()
	}

	delete(m.sessions, sessionID)
	return nil
}

// DisconnectAll closes all SSH sessions
func (m *Manager) DisconnectAll() {
	m.mu.Lock()
	ids := make([]string, 0, len(m.sessions))
	for id := range m.sessions {
		ids = append(ids, id)
	}
	m.mu.Unlock()

	for _, id := range ids {
		m.Disconnect(id)
	}
}

// IsConnected checks if a session is still connected
func (m *Manager) IsConnected(sessionID string) bool {
	session, err := m.GetSession(sessionID)
	if err != nil {
		return false
	}

	session.mu.Lock()
	defer session.mu.Unlock()

	if !session.Connected {
		return false
	}

	// Check connection health
	_, _, err = session.Client.SendRequest("keepalive@simplessh", true, nil)
	if err != nil {
		session.Connected = false
		return false
	}

	return true
}

// TestConnection tests SSH connectivity without establishing a full session
func TestConnection(host string, port int, username string, authType string, password string, keyPath string, keyPassphrase string, timeout int) error {
	var authMethods []gossh.AuthMethod

	switch authType {
	case "password":
		authMethods = append(authMethods, gossh.Password(password))
	case "privatekey":
		key, err := os.ReadFile(keyPath)
		if err != nil {
			return fmt.Errorf("failed to read private key: %w", err)
		}
		var signer gossh.Signer
		if keyPassphrase != "" {
			signer, err = gossh.ParsePrivateKeyWithPassphrase(key, []byte(keyPassphrase))
		} else {
			signer, err = gossh.ParsePrivateKey(key)
		}
		if err != nil {
			return fmt.Errorf("failed to parse private key: %w", err)
		}
		authMethods = append(authMethods, gossh.PublicKeys(signer))
	}

	dur := time.Duration(timeout) * time.Second
	if dur == 0 {
		dur = 10 * time.Second
	}

	config := &gossh.ClientConfig{
		User:            username,
		Auth:            authMethods,
		Timeout:         dur,
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
	}

	addr := fmt.Sprintf("%s:%d", host, port)
	conn, err := net.DialTimeout("tcp", addr, dur)
	if err != nil {
		return fmt.Errorf("connection failed: %w", err)
	}

	c, chans, reqs, err := gossh.NewClientConn(conn, addr, config)
	if err != nil {
		conn.Close()
		if strings.Contains(err.Error(), "unable to authenticate") {
			return fmt.Errorf("authentication failed: invalid credentials")
		}
		return fmt.Errorf("SSH handshake failed: %w", err)
	}

	client := gossh.NewClient(c, chans, reqs)
	client.Close()
	return nil
}
