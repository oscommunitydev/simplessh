package sftp

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"simplessh/internal/models"

	"github.com/pkg/sftp"
	gossh "golang.org/x/crypto/ssh"
)

// Client wraps an SFTP client with helper methods
type Client struct {
	sftpClient *sftp.Client
	sshClient  *gossh.Client
}

// NewClient creates a new SFTP client from an existing SSH client
func NewClient(sshClient *gossh.Client) (*Client, error) {
	sftpClient, err := sftp.NewClient(sshClient)
	if err != nil {
		return nil, fmt.Errorf("failed to create SFTP client: %w", err)
	}

	return &Client{
		sftpClient: sftpClient,
		sshClient:  sshClient,
	}, nil
}

// Close closes the SFTP client
func (c *Client) Close() error {
	if c.sftpClient != nil {
		return c.sftpClient.Close()
	}
	return nil
}

// ListDirectory lists files and directories in the given path
func (c *Client) ListDirectory(path string) ([]models.FileInfo, error) {
	entries, err := c.sftpClient.ReadDir(path)
	if err != nil {
		return nil, fmt.Errorf("failed to list directory: %w", err)
	}

	files := make([]models.FileInfo, 0, len(entries))
	for _, entry := range entries {
		fullPath := filepath.ToSlash(filepath.Join(path, entry.Name()))
		fi := models.FileInfo{
			Name:        entry.Name(),
			Path:        fullPath,
			Size:        entry.Size(),
			IsDir:       entry.IsDir(),
			Permissions: entry.Mode().String(),
			ModTime:     entry.ModTime().Format(time.RFC3339),
		}
		files = append(files, fi)
	}

	// Sort: directories first, then alphabetically
	sort.Slice(files, func(i, j int) bool {
		if files[i].IsDir != files[j].IsDir {
			return files[i].IsDir
		}
		return strings.ToLower(files[i].Name) < strings.ToLower(files[j].Name)
	})

	return files, nil
}

// GetHomeDirectory returns the remote home directory
func (c *Client) GetHomeDirectory() (string, error) {
	home, err := c.sftpClient.Getwd()
	if err != nil {
		return "/", nil
	}
	return home, nil
}

// DownloadFile downloads a file from the remote server
func (c *Client) DownloadFile(remotePath, localPath string) error {
	// Open remote file
	remoteFile, err := c.sftpClient.Open(remotePath)
	if err != nil {
		return fmt.Errorf("failed to open remote file: %w", err)
	}
	defer remoteFile.Close()

	// Create local directory if needed
	localDir := filepath.Dir(localPath)
	if err := os.MkdirAll(localDir, 0755); err != nil {
		return fmt.Errorf("failed to create local directory: %w", err)
	}

	// Create local file
	localFile, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("failed to create local file: %w", err)
	}
	defer localFile.Close()

	// Copy
	_, err = io.Copy(localFile, remoteFile)
	if err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}

	return nil
}

// UploadFile uploads a file to the remote server
func (c *Client) UploadFile(localPath, remotePath string) error {
	// Open local file
	localFile, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("failed to open local file: %w", err)
	}
	defer localFile.Close()

	// Create remote file
	remoteFile, err := c.sftpClient.Create(remotePath)
	if err != nil {
		return fmt.Errorf("failed to create remote file: %w", err)
	}
	defer remoteFile.Close()

	// Copy
	_, err = io.Copy(remoteFile, localFile)
	if err != nil {
		return fmt.Errorf("failed to upload file: %w", err)
	}

	return nil
}

// DeleteFile deletes a remote file
func (c *Client) DeleteFile(remotePath string) error {
	return c.sftpClient.Remove(remotePath)
}

// DeleteDirectory deletes a remote directory recursively
func (c *Client) DeleteDirectory(remotePath string) error {
	entries, err := c.sftpClient.ReadDir(remotePath)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		fullPath := filepath.ToSlash(filepath.Join(remotePath, entry.Name()))
		if entry.IsDir() {
			if err := c.DeleteDirectory(fullPath); err != nil {
				return err
			}
		} else {
			if err := c.sftpClient.Remove(fullPath); err != nil {
				return err
			}
		}
	}

	return c.sftpClient.RemoveDirectory(remotePath)
}

// CreateDirectory creates a remote directory
func (c *Client) CreateDirectory(remotePath string) error {
	return c.sftpClient.MkdirAll(remotePath)
}

// Rename renames a remote file or directory
func (c *Client) Rename(oldPath, newPath string) error {
	return c.sftpClient.Rename(oldPath, newPath)
}

// ReadFile reads a remote file content
func (c *Client) ReadFile(remotePath string) (string, error) {
	file, err := c.sftpClient.Open(remotePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Limit to 10MB
	stat, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("failed to stat file: %w", err)
	}
	if stat.Size() > 10*1024*1024 {
		return "", fmt.Errorf("file too large to read (max 10MB)")
	}

	content, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	return string(content), nil
}

// WriteFile writes content to a remote file
func (c *Client) WriteFile(remotePath, content string) error {
	file, err := c.sftpClient.Create(remotePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	_, err = file.Write([]byte(content))
	return err
}

// GetFileInfo returns information about a remote file
func (c *Client) GetFileInfo(remotePath string) (models.FileInfo, error) {
	stat, err := c.sftpClient.Stat(remotePath)
	if err != nil {
		return models.FileInfo{}, fmt.Errorf("failed to stat file: %w", err)
	}

	return models.FileInfo{
		Name:        stat.Name(),
		Path:        remotePath,
		Size:        stat.Size(),
		IsDir:       stat.IsDir(),
		Permissions: stat.Mode().String(),
		ModTime:     stat.ModTime().Format(time.RFC3339),
	}, nil
}

// Stat returns file stat info
func (c *Client) Stat(remotePath string) (os.FileInfo, error) {
	return c.sftpClient.Stat(remotePath)
}
