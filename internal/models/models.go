package models

// AuthType represents the authentication method
type AuthType string

const (
	AuthPassword   AuthType = "password"
	AuthPrivateKey AuthType = "privatekey"
)

// ServerConnection represents a saved SSH server connection
type ServerConnection struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Host     string   `json:"host"`
	Port     int      `json:"port"`
	Username string   `json:"username"`
	AuthType AuthType `json:"authType"`
	// Password is stored encrypted
	Password string `json:"password,omitempty"`
	// KeyPath is the path to the private key file
	KeyPath string `json:"keyPath,omitempty"`
	// KeyPassphrase is the passphrase for the private key (encrypted)
	KeyPassphrase string `json:"keyPassphrase,omitempty"`
	// Group for organizing connections
	Group string `json:"group,omitempty"`
	// Tags for filtering
	Tags []string `json:"tags,omitempty"`
	// Color for UI representation
	Color string `json:"color,omitempty"`
	// Notes for additional info
	Notes string `json:"notes,omitempty"`
	// KeepAlive interval in seconds (0 = disabled)
	KeepAliveInterval int `json:"keepAliveInterval,omitempty"`
	// ConnectionTimeout in seconds
	ConnectionTimeout int `json:"connectionTimeout,omitempty"`
	// CreatedAt timestamp
	CreatedAt string `json:"createdAt"`
	// UpdatedAt timestamp
	UpdatedAt string `json:"updatedAt"`
	// LastConnectedAt timestamp
	LastConnectedAt string `json:"lastConnectedAt,omitempty"`
}

// FileInfo represents a remote file/directory
type FileInfo struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Size        int64  `json:"size"`
	IsDir       bool   `json:"isDir"`
	Permissions string `json:"permissions"`
	ModTime     string `json:"modTime"`
	Owner       string `json:"owner"`
}

// TransferProgress represents file transfer progress
type TransferProgress struct {
	FileName    string  `json:"fileName"`
	TotalBytes  int64   `json:"totalBytes"`
	Transferred int64   `json:"transferred"`
	Percentage  float64 `json:"percentage"`
	Speed       string  `json:"speed"`
	Status      string  `json:"status"` // "uploading", "downloading", "completed", "error"
}

// AppSettings represents application settings
type AppSettings struct {
	Language        string `json:"language"`
	Theme           string `json:"theme"` // "dark", "light", "system"
	FontSize        int    `json:"fontSize"`
	FontFamily      string `json:"fontFamily"`
	DefaultPort     int    `json:"defaultPort"`
	DefaultTimeout  int    `json:"defaultTimeout"`
	KeepAlive       int    `json:"keepAlive"`
	SessionLogging  bool   `json:"sessionLogging"`
	LogDirectory    string `json:"logDirectory"`
	ConfirmOnDelete bool   `json:"confirmOnDelete"`
}

// TerminalData represents data sent to/from the terminal
type TerminalData struct {
	SessionID string `json:"sessionId"`
	Data      string `json:"data"`
}

// TerminalResize represents terminal resize event
type TerminalResize struct {
	SessionID string `json:"sessionId"`
	Cols      int    `json:"cols"`
	Rows      int    `json:"rows"`
}

// ConnectionStatus represents the status of an SSH connection
type ConnectionStatus struct {
	SessionID string `json:"sessionId"`
	ServerID  string `json:"serverId"`
	Status    string `json:"status"` // "connecting", "connected", "disconnected", "error"
	Message   string `json:"message,omitempty"`
}

// DialogResult represents a file dialog result
type DialogResult struct {
	FilePath string `json:"filePath"`
	Canceled bool   `json:"canceled"`
}
