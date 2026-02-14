package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"simplessh/internal/models"
	sftppkg "simplessh/internal/sftp"
	sshpkg "simplessh/internal/ssh"
	"simplessh/internal/storage"

	"github.com/google/uuid"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx        context.Context
	storage    *storage.Storage
	sshManager *sshpkg.Manager
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		sshManager: sshpkg.NewManager(),
	}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	store, err := storage.NewStorage()
	if err != nil {
		fmt.Printf("Failed to initialize storage: %v\n", err)
		return
	}
	a.storage = store
}

// shutdown is called when the app is closing
func (a *App) shutdown(ctx context.Context) {
	a.sshManager.DisconnectAll()
}

// ==================== Connection Management ====================

// GetConnections returns all saved connections (with masked passwords)
func (a *App) GetConnections() ([]models.ServerConnection, error) {
	connections, err := a.storage.LoadConnections()
	if err != nil {
		return nil, err
	}

	// Mask sensitive data for frontend display
	for i := range connections {
		if connections[i].Password != "" {
			connections[i].Password = "••••••••"
		}
		if connections[i].KeyPassphrase != "" {
			connections[i].KeyPassphrase = "••••••••"
		}
	}

	return connections, nil
}

// AddConnection adds a new SSH connection
func (a *App) AddConnection(conn models.ServerConnection) (models.ServerConnection, error) {
	if conn.Host == "" {
		return conn, fmt.Errorf("host is required")
	}
	if conn.Username == "" {
		return conn, fmt.Errorf("username is required")
	}
	if conn.Port == 0 {
		conn.Port = 22
	}
	if conn.Name == "" {
		conn.Name = fmt.Sprintf("%s@%s", conn.Username, conn.Host)
	}
	if conn.AuthType == "" {
		conn.AuthType = models.AuthPassword
	}
	if conn.ConnectionTimeout == 0 {
		conn.ConnectionTimeout = 30
	}

	return a.storage.AddConnection(conn)
}

// UpdateConnection updates an existing connection
func (a *App) UpdateConnection(conn models.ServerConnection) error {
	return a.storage.UpdateConnection(conn)
}

// DeleteConnection deletes a connection
func (a *App) DeleteConnection(id string) error {
	return a.storage.DeleteConnection(id)
}

// DuplicateConnection duplicates a connection
func (a *App) DuplicateConnection(id string) (models.ServerConnection, error) {
	return a.storage.DuplicateConnection(id)
}

// GetGroups returns all connection groups
func (a *App) GetGroups() ([]string, error) {
	return a.storage.GetGroups()
}

// ==================== SSH Session Management ====================

// ConnectSSH establishes an SSH connection and returns the session ID
func (a *App) ConnectSSH(serverID string) (string, error) {
	conn, err := a.storage.GetConnection(serverID)
	if err != nil {
		return "", fmt.Errorf("failed to get connection: %w", err)
	}

	sessionID := uuid.New().String()

	// Get settings for defaults
	settings, _ := a.storage.LoadSettings()
	logFile := ""
	if settings.SessionLogging {
		logDir := settings.LogDirectory
		if logDir == "" {
			logDir = filepath.Join(a.storage.GetDataDir(), "logs")
		}
		os.MkdirAll(logDir, 0700)
		logFile = filepath.Join(logDir, fmt.Sprintf("%s_%s.log", conn.Name, time.Now().Format("20060102_150405")))
	}

	keepAlive := conn.KeepAliveInterval
	if keepAlive == 0 {
		keepAlive = settings.KeepAlive
	}

	timeout := conn.ConnectionTimeout
	if timeout == 0 {
		timeout = settings.DefaultTimeout
	}

	config := sshpkg.ConnectConfig{
		SessionID:     sessionID,
		ServerID:      serverID,
		Host:          conn.Host,
		Port:          conn.Port,
		Username:      conn.Username,
		AuthType:      string(conn.AuthType),
		Password:      conn.Password,
		KeyPath:       conn.KeyPath,
		KeyPassphrase: conn.KeyPassphrase,
		Timeout:       timeout,
		KeepAlive:     keepAlive,
		LogFile:       logFile,
	}

	_, err = a.sshManager.Connect(config)
	if err != nil {
		return "", err
	}

	// Update last connected timestamp
	a.storage.UpdateLastConnected(serverID)

	// Start reading output in background
	go a.readSSHOutput(sessionID)

	// Emit connection status
	wailsRuntime.EventsEmit(a.ctx, "ssh:status", models.ConnectionStatus{
		SessionID: sessionID,
		ServerID:  serverID,
		Status:    "connected",
	})

	return sessionID, nil
}

// readSSHOutput continuously reads SSH output and emits events
func (a *App) readSSHOutput(sessionID string) {
	for {
		data, err := a.sshManager.Read(sessionID)
		if err != nil {
			wailsRuntime.EventsEmit(a.ctx, "ssh:status", models.ConnectionStatus{
				SessionID: sessionID,
				Status:    "disconnected",
				Message:   err.Error(),
			})
			return
		}
		if data != "" {
			wailsRuntime.EventsEmit(a.ctx, "ssh:output", models.TerminalData{
				SessionID: sessionID,
				Data:      data,
			})
		}
	}
}

// WriteSSH sends data to an SSH session
func (a *App) WriteSSH(sessionID string, data string) error {
	return a.sshManager.Write(sessionID, data)
}

// ResizeSSH resizes the terminal
func (a *App) ResizeSSH(sessionID string, cols int, rows int) error {
	return a.sshManager.Resize(sessionID, cols, rows)
}

// DisconnectSSH disconnects an SSH session
func (a *App) DisconnectSSH(sessionID string) error {
	err := a.sshManager.Disconnect(sessionID)
	if err == nil {
		wailsRuntime.EventsEmit(a.ctx, "ssh:status", models.ConnectionStatus{
			SessionID: sessionID,
			Status:    "disconnected",
		})
	}
	return err
}

// IsSSHConnected checks if a session is connected
func (a *App) IsSSHConnected(sessionID string) bool {
	return a.sshManager.IsConnected(sessionID)
}

// TestSSHConnection tests connectivity without creating a session
func (a *App) TestSSHConnection(host string, port int, username string, authType string, password string, keyPath string, keyPassphrase string) error {
	settings, _ := a.storage.LoadSettings()
	timeout := settings.DefaultTimeout
	if timeout == 0 {
		timeout = 10
	}
	return sshpkg.TestConnection(host, port, username, authType, password, keyPath, keyPassphrase, timeout)
}

// ==================== SFTP Operations ====================

func (a *App) createSFTPClient(sessionID string) (*sftppkg.Client, error) {
	session, err := a.sshManager.GetSession(sessionID)
	if err != nil {
		return nil, err
	}
	return sftppkg.NewClient(session.Client)
}

// SFTPListDirectory lists a remote directory
func (a *App) SFTPListDirectory(sessionID string, path string) ([]models.FileInfo, error) {
	client, err := a.createSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	return client.ListDirectory(path)
}

// SFTPGetHomeDir returns the remote home directory
func (a *App) SFTPGetHomeDir(sessionID string) (string, error) {
	client, err := a.createSFTPClient(sessionID)
	if err != nil {
		return "", err
	}
	defer client.Close()
	return client.GetHomeDirectory()
}

// SFTPDownloadFile downloads a file from remote server
func (a *App) SFTPDownloadFile(sessionID string, remotePath string) (string, error) {
	client, err := a.createSFTPClient(sessionID)
	if err != nil {
		return "", err
	}
	defer client.Close()

	// Ask user where to save
	saveDialog, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		DefaultFilename: filepath.Base(remotePath),
		Title:           "Save File",
	})
	if err != nil || saveDialog == "" {
		return "", fmt.Errorf("download cancelled")
	}

	wailsRuntime.EventsEmit(a.ctx, "sftp:progress", models.TransferProgress{
		FileName: filepath.Base(remotePath),
		Status:   "downloading",
	})

	err = client.DownloadFile(remotePath, saveDialog)
	if err != nil {
		wailsRuntime.EventsEmit(a.ctx, "sftp:progress", models.TransferProgress{
			FileName: filepath.Base(remotePath),
			Status:   "error",
		})
		return "", err
	}

	wailsRuntime.EventsEmit(a.ctx, "sftp:progress", models.TransferProgress{
		FileName:   filepath.Base(remotePath),
		Status:     "completed",
		Percentage: 100,
	})

	return saveDialog, nil
}

// SFTPUploadFile uploads a file to the remote server
func (a *App) SFTPUploadFile(sessionID string, remotePath string) error {
	client, err := a.createSFTPClient(sessionID)
	if err != nil {
		return err
	}
	defer client.Close()

	// Ask user to select file
	openDialog, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Select File to Upload",
	})
	if err != nil || openDialog == "" {
		return fmt.Errorf("upload cancelled")
	}

	fileName := filepath.Base(openDialog)
	destPath := filepath.ToSlash(filepath.Join(remotePath, fileName))

	wailsRuntime.EventsEmit(a.ctx, "sftp:progress", models.TransferProgress{
		FileName: fileName,
		Status:   "uploading",
	})

	err = client.UploadFile(openDialog, destPath)
	if err != nil {
		wailsRuntime.EventsEmit(a.ctx, "sftp:progress", models.TransferProgress{
			FileName: fileName,
			Status:   "error",
		})
		return err
	}

	wailsRuntime.EventsEmit(a.ctx, "sftp:progress", models.TransferProgress{
		FileName:   fileName,
		Status:     "completed",
		Percentage: 100,
	})

	return nil
}

// SFTPDeleteFile deletes a remote file
func (a *App) SFTPDeleteFile(sessionID string, remotePath string) error {
	client, err := a.createSFTPClient(sessionID)
	if err != nil {
		return err
	}
	defer client.Close()

	info, err := client.Stat(remotePath)
	if err != nil {
		return err
	}

	if info.IsDir() {
		return client.DeleteDirectory(remotePath)
	}
	return client.DeleteFile(remotePath)
}

// SFTPCreateDirectory creates a remote directory
func (a *App) SFTPCreateDirectory(sessionID string, remotePath string) error {
	client, err := a.createSFTPClient(sessionID)
	if err != nil {
		return err
	}
	defer client.Close()
	return client.CreateDirectory(remotePath)
}

// SFTPRename renames a remote file or directory
func (a *App) SFTPRename(sessionID string, oldPath string, newPath string) error {
	client, err := a.createSFTPClient(sessionID)
	if err != nil {
		return err
	}
	defer client.Close()
	return client.Rename(oldPath, newPath)
}

// SFTPReadFile reads a remote file content
func (a *App) SFTPReadFile(sessionID string, remotePath string) (string, error) {
	client, err := a.createSFTPClient(sessionID)
	if err != nil {
		return "", err
	}
	defer client.Close()
	return client.ReadFile(remotePath)
}

// SFTPWriteFile writes content to a remote file
func (a *App) SFTPWriteFile(sessionID string, remotePath string, content string) error {
	client, err := a.createSFTPClient(sessionID)
	if err != nil {
		return err
	}
	defer client.Close()
	return client.WriteFile(remotePath, content)
}

// SFTPUploadData uploads file data (from frontend drag & drop)
func (a *App) SFTPUploadData(sessionID string, remotePath string, fileName string, dataBase64 string) error {
	client, err := a.createSFTPClient(sessionID)
	if err != nil {
		return err
	}
	defer client.Close()

	data, err := base64.StdEncoding.DecodeString(dataBase64)
	if err != nil {
		return fmt.Errorf("failed to decode file data: %w", err)
	}

	destPath := remotePath
	if !strings.HasSuffix(remotePath, "/"+fileName) {
		destPath = filepath.ToSlash(filepath.Join(remotePath, fileName))
	}

	return client.WriteFile(destPath, string(data))
}

// ==================== Settings ====================

// GetSettings returns application settings
func (a *App) GetSettings() (models.AppSettings, error) {
	return a.storage.LoadSettings()
}

// SaveSettings saves application settings
func (a *App) SaveSettings(settings models.AppSettings) error {
	return a.storage.SaveSettings(settings)
}

// ==================== Utility ====================

// SelectFile opens a file dialog for selecting a private key
func (a *App) SelectFile() (string, error) {
	file, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Select Private Key",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Private Keys", Pattern: "*.pem;*.key;*id_rsa;*id_ed25519;*id_ecdsa"},
			{DisplayName: "All Files", Pattern: "*.*"},
		},
	})
	if err != nil {
		return "", err
	}
	return file, nil
}

// SelectDirectory opens a directory dialog
func (a *App) SelectDirectory() (string, error) {
	dir, err := wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Select Directory",
	})
	if err != nil {
		return "", err
	}
	return dir, nil
}

// GetAppVersion returns the app version
func (a *App) GetAppVersion() string {
	return "1.0.0"
}
