package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"simplessh/internal/crypto"
	"simplessh/internal/models"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Storage handles encrypted persistent storage for connections and settings
type Storage struct {
	mu       sync.RWMutex
	dataDir  string
	connFile string
	settFile string
	key      string
}

// ConnectionsData represents the stored connections file structure
type ConnectionsData struct {
	Version     int                       `json:"version"`
	Connections []models.ServerConnection `json:"connections"`
	UpdatedAt   string                    `json:"updatedAt"`
}

// NewStorage creates a new storage instance
func NewStorage() (*Storage, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	dataDir := filepath.Join(homeDir, ".simplessh")
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	// Create logs directory
	logsDir := filepath.Join(dataDir, "logs")
	if err := os.MkdirAll(logsDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create logs directory: %w", err)
	}

	return &Storage{
		dataDir:  dataDir,
		connFile: filepath.Join(dataDir, "connections.enc"),
		settFile: filepath.Join(dataDir, "settings.json"),
		key:      crypto.GetMachineKey(),
	}, nil
}

// GetDataDir returns the data directory path
func (s *Storage) GetDataDir() string {
	return s.dataDir
}

// SaveConnections saves all connections to encrypted storage
func (s *Storage) SaveConnections(connections []models.ServerConnection) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data := ConnectionsData{
		Version:     1,
		Connections: connections,
		UpdatedAt:   time.Now().UTC().Format(time.RFC3339),
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal connections: %w", err)
	}

	encrypted, err := crypto.Encrypt(string(jsonData), s.key)
	if err != nil {
		return fmt.Errorf("failed to encrypt connections: %w", err)
	}

	if err := os.WriteFile(s.connFile, []byte(encrypted), 0600); err != nil {
		return fmt.Errorf("failed to write connections file: %w", err)
	}

	return nil
}

// LoadConnections loads all connections from encrypted storage
func (s *Storage) LoadConnections() ([]models.ServerConnection, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, err := os.Stat(s.connFile); os.IsNotExist(err) {
		return []models.ServerConnection{}, nil
	}

	encryptedData, err := os.ReadFile(s.connFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read connections file: %w", err)
	}

	decrypted, err := crypto.Decrypt(string(encryptedData), s.key)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt connections: %w", err)
	}

	var data ConnectionsData
	if err := json.Unmarshal([]byte(decrypted), &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal connections: %w", err)
	}

	return data.Connections, nil
}

// AddConnection adds a new connection
func (s *Storage) AddConnection(conn models.ServerConnection) (models.ServerConnection, error) {
	connections, err := s.LoadConnections()
	if err != nil {
		return conn, err
	}

	conn.ID = uuid.New().String()
	conn.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	conn.UpdatedAt = conn.CreatedAt

	// Encrypt sensitive fields
	if conn.Password != "" {
		encrypted, err := crypto.Encrypt(conn.Password, s.key)
		if err != nil {
			return conn, fmt.Errorf("failed to encrypt password: %w", err)
		}
		conn.Password = encrypted
	}
	if conn.KeyPassphrase != "" {
		encrypted, err := crypto.Encrypt(conn.KeyPassphrase, s.key)
		if err != nil {
			return conn, fmt.Errorf("failed to encrypt key passphrase: %w", err)
		}
		conn.KeyPassphrase = encrypted
	}

	connections = append(connections, conn)
	if err := s.SaveConnections(connections); err != nil {
		return conn, err
	}

	return conn, nil
}

// UpdateConnection updates an existing connection
func (s *Storage) UpdateConnection(conn models.ServerConnection) error {
	connections, err := s.LoadConnections()
	if err != nil {
		return err
	}

	for i, c := range connections {
		if c.ID == conn.ID {
			conn.CreatedAt = c.CreatedAt
			conn.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

			// Re-encrypt password if it changed
			if conn.Password != "" && conn.Password != c.Password {
				encrypted, err := crypto.Encrypt(conn.Password, s.key)
				if err != nil {
					return fmt.Errorf("failed to encrypt password: %w", err)
				}
				conn.Password = encrypted
			}
			if conn.KeyPassphrase != "" && conn.KeyPassphrase != c.KeyPassphrase {
				encrypted, err := crypto.Encrypt(conn.KeyPassphrase, s.key)
				if err != nil {
					return fmt.Errorf("failed to encrypt key passphrase: %w", err)
				}
				conn.KeyPassphrase = encrypted
			}

			connections[i] = conn
			return s.SaveConnections(connections)
		}
	}

	return fmt.Errorf("connection not found: %s", conn.ID)
}

// DeleteConnection deletes a connection by ID
func (s *Storage) DeleteConnection(id string) error {
	connections, err := s.LoadConnections()
	if err != nil {
		return err
	}

	var filtered []models.ServerConnection
	for _, c := range connections {
		if c.ID != id {
			filtered = append(filtered, c)
		}
	}

	if len(filtered) == len(connections) {
		return fmt.Errorf("connection not found: %s", id)
	}

	return s.SaveConnections(filtered)
}

// DuplicateConnection creates a copy of an existing connection
func (s *Storage) DuplicateConnection(id string) (models.ServerConnection, error) {
	connections, err := s.LoadConnections()
	if err != nil {
		return models.ServerConnection{}, err
	}

	for _, c := range connections {
		if c.ID == id {
			newConn := c
			newConn.ID = uuid.New().String()
			newConn.Name = c.Name + " (Copy)"
			newConn.CreatedAt = time.Now().UTC().Format(time.RFC3339)
			newConn.UpdatedAt = newConn.CreatedAt
			newConn.LastConnectedAt = ""

			connections = append(connections, newConn)
			if err := s.SaveConnections(connections); err != nil {
				return models.ServerConnection{}, err
			}
			return newConn, nil
		}
	}

	return models.ServerConnection{}, fmt.Errorf("connection not found: %s", id)
}

// GetConnection returns a connection by ID with decrypted credentials
func (s *Storage) GetConnection(id string) (models.ServerConnection, error) {
	connections, err := s.LoadConnections()
	if err != nil {
		return models.ServerConnection{}, err
	}

	for _, c := range connections {
		if c.ID == id {
			// Decrypt sensitive fields for use
			if c.Password != "" {
				decrypted, err := crypto.Decrypt(c.Password, s.key)
				if err != nil {
					return c, fmt.Errorf("failed to decrypt password: %w", err)
				}
				c.Password = decrypted
			}
			if c.KeyPassphrase != "" {
				decrypted, err := crypto.Decrypt(c.KeyPassphrase, s.key)
				if err != nil {
					return c, fmt.Errorf("failed to decrypt key passphrase: %w", err)
				}
				c.KeyPassphrase = decrypted
			}
			return c, nil
		}
	}

	return models.ServerConnection{}, fmt.Errorf("connection not found: %s", id)
}

// UpdateLastConnected updates the lastConnectedAt timestamp
func (s *Storage) UpdateLastConnected(id string) error {
	connections, err := s.LoadConnections()
	if err != nil {
		return err
	}

	for i, c := range connections {
		if c.ID == id {
			connections[i].LastConnectedAt = time.Now().UTC().Format(time.RFC3339)
			return s.SaveConnections(connections)
		}
	}

	return nil
}

// SaveSettings saves application settings
func (s *Storage) SaveSettings(settings models.AppSettings) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal settings: %w", err)
	}

	return os.WriteFile(s.settFile, data, 0600)
}

// LoadSettings loads application settings
func (s *Storage) LoadSettings() (models.AppSettings, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	defaults := models.AppSettings{
		Language:        "en",
		Theme:           "dark",
		FontSize:        14,
		FontFamily:      "JetBrains Mono, Consolas, monospace",
		DefaultPort:     22,
		DefaultTimeout:  30,
		KeepAlive:       60,
		SessionLogging:  false,
		LogDirectory:    filepath.Join(s.dataDir, "logs"),
		ConfirmOnDelete: true,
	}

	if _, err := os.Stat(s.settFile); os.IsNotExist(err) {
		return defaults, nil
	}

	data, err := os.ReadFile(s.settFile)
	if err != nil {
		return defaults, nil
	}

	var settings models.AppSettings
	if err := json.Unmarshal(data, &settings); err != nil {
		return defaults, nil
	}

	// Apply defaults for missing fields
	if settings.FontSize == 0 {
		settings.FontSize = defaults.FontSize
	}
	if settings.FontFamily == "" {
		settings.FontFamily = defaults.FontFamily
	}
	if settings.DefaultPort == 0 {
		settings.DefaultPort = defaults.DefaultPort
	}
	if settings.DefaultTimeout == 0 {
		settings.DefaultTimeout = defaults.DefaultTimeout
	}

	return settings, nil
}

// GetGroups returns unique group names from all connections
func (s *Storage) GetGroups() ([]string, error) {
	connections, err := s.LoadConnections()
	if err != nil {
		return nil, err
	}

	groupMap := make(map[string]bool)
	for _, c := range connections {
		if c.Group != "" {
			groupMap[c.Group] = true
		}
	}

	groups := make([]string, 0, len(groupMap))
	for g := range groupMap {
		groups = append(groups, g)
	}

	return groups, nil
}
