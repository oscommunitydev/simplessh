# SimpleSSH - Modern Desktop SSH Client

A full-featured, secure SSH desktop client built with **Wails v2** (Go backend) and **Vue 3** (frontend).

![SimpleSSH](https://img.shields.io/badge/SimpleSSH-v1.0.0-6366f1?style=for-the-badge&logo=terminal)
![Go](https://img.shields.io/badge/Go-1.23-00ADD8?style=flat-square&logo=go)
![Vue.js](https://img.shields.io/badge/Vue-3-4FC08D?style=flat-square&logo=vuedotjs)
![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)

---

## ✨ Features

### SSH Connection Manager
- Add, Edit, Delete, Duplicate server connections
- Group servers with folders/tags
- Search & filter connections
- Connection testing before saving
- Quick-connect with double-click

### SSH Terminal
- Fully interactive terminal powered by **xterm.js**
- Real-time input/output with colored output
- Terminal resize support
- Multiple tabs (simultaneous connections)
- Reconnect option on disconnect
- Keep-alive support
- Session logging

### SFTP File Manager
- Remote file browser with breadcrumb navigation
- Upload / Download files
- Drag & Drop upload support
- Create directories, rename, delete
- Inline remote file editor (up to 10MB)
- File size & permissions display

### Security
- **AES-256-GCM** encrypted credential storage
- **PBKDF2** key derivation with 100,000 iterations
- Unique random salt per encryption operation
- No plaintext passwords ever stored
- File permissions set to `0600` (owner-only)
- Secure key file handling

### UI/UX
- Modern glassmorphism design
- Dark / Light mode toggle
- Smooth CSS animations & transitions
- Responsive sidebar navigation
- Toast notifications with auto-dismiss
- Loading states throughout
- Custom scrollbars

### Internationalization (i18n)
- 🇺🇸 English
- 🇷🇺 Русский (Russian)
- 🇺🇿 O'zbekcha (Uzbek)
- Language persists across sessions
- All UI text is fully translatable

---

## 🏗 Project Structure

```
simplessh/
├── main.go                          # Wails entry point
├── app.go                           # Main application (all bound methods)
├── wails.json                       # Wails configuration
├── go.mod / go.sum                  # Go dependencies
│
├── internal/
│   ├── crypto/
│   │   └── encryption.go            # AES-256-GCM encryption/decryption
│   ├── models/
│   │   └── models.go                # Data structures (Connection, FileInfo, etc.)
│   ├── ssh/
│   │   └── manager.go               # SSH session manager (connect, PTY, I/O)
│   ├── sftp/
│   │   └── client.go                # SFTP client wrapper
│   └── storage/
│       └── storage.go               # Encrypted persistent storage
│
├── frontend/
│   ├── index.html                   # HTML entry point
│   ├── package.json                 # NPM dependencies
│   ├── vite.config.js               # Vite configuration
│   ├── tailwind.config.js           # TailwindCSS configuration
│   ├── postcss.config.js            # PostCSS configuration
│   │
│   ├── src/
│   │   ├── main.js                  # Vue app entry
│   │   ├── App.vue                  # Root layout (sidebar + router)
│   │   ├── style.css                # Global styles + Tailwind
│   │   │
│   │   ├── views/
│   │   │   ├── ConnectionsView.vue  # Connection manager UI
│   │   │   ├── TerminalView.vue     # Terminal with xterm.js
│   │   │   ├── SFTPView.vue         # SFTP file browser
│   │   │   ├── SettingsView.vue     # App settings
│   │   │   └── AboutView.vue        # About page
│   │   │
│   │   ├── components/
│   │   │   ├── ConnectionModal.vue  # Add/Edit connection form
│   │   │   └── NotificationToast.vue # Toast notifications
│   │   │
│   │   ├── stores/
│   │   │   ├── connections.js       # Pinia store: connections
│   │   │   ├── terminal.js          # Pinia store: terminal sessions
│   │   │   └── settings.js          # Pinia store: app settings
│   │   │
│   │   ├── composables/
│   │   │   └── useNotifications.js  # Notification composable
│   │   │
│   │   ├── router/
│   │   │   └── index.js             # Vue Router configuration
│   │   │
│   │   └── i18n/
│   │       ├── index.js             # i18n setup
│   │       └── locales/
│   │           ├── en.js            # English translations
│   │           ├── ru.js            # Russian translations
│   │           └── uz.js            # Uzbek translations
│   │
│   └── wailsjs/                     # Auto-generated Wails bindings
│       ├── go/main/App.js
│       └── runtime/runtime.js
│
└── build/
    ├── appicon.png
    └── windows/
        ├── icon.ico
        └── info.json
```

---

## 🚀 Getting Started

### Prerequisites

- **Go** 1.21+ → [Install Go](https://go.dev/dl/)
- **Node.js** 18+ → [Install Node.js](https://nodejs.org/)
- **Wails v2** CLI → Install with:
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```
- **System Dependencies** (Linux only):
  ```bash
  sudo apt install libgtk-3-dev libwebkit2gtk-4.0-dev
  ```

### Development Mode

```bash
cd simplessh
wails dev
```

This starts the application in development mode with:
- Hot-reload for frontend changes
- Auto-recompile for Go backend changes
- DevTools available

### Production Build

```bash
# Windows
wails build

# Linux
wails build -platform linux/amd64

# macOS
wails build -platform darwin/amd64
# macOS ARM
wails build -platform darwin/arm64

# Cross-compile all platforms
wails build -platform "windows/amd64,linux/amd64,darwin/amd64"
```

The output binary will be in `build/bin/`.

---

## 🔐 Security Architecture

### Credential Encryption

All sensitive data (passwords, key passphrases) are encrypted before storage:

```
Plaintext Password
        ↓
Generate Random Salt (32 bytes)
        ↓
PBKDF2(password, salt, 100000 iterations, SHA-256) → AES Key (256 bits)
        ↓
Generate Random Nonce (12 bytes)
        ↓
AES-256-GCM Encrypt(plaintext, key, nonce)
        ↓
Base64(salt + nonce + ciphertext) → Stored Value
```

### Storage Security

- Connection file: `~/.simplessh/connections.enc` (encrypted)
- Settings file: `~/.simplessh/settings.json` (non-sensitive)
- Log files: `~/.simplessh/logs/` (optional)
- All files created with `0600` permissions (owner-only read/write)

### Key Points

1. **No plaintext passwords** are ever written to disk
2. **Unique salt** for every encryption operation prevents rainbow table attacks
3. **100,000 PBKDF2 iterations** provide resistance against brute-force
4. **AES-256-GCM** provides both confidentiality and integrity
5. **Machine-specific key** prevents credential file portability attacks

---

## 🛠 Tech Stack

| Component | Technology |
|-----------|-----------|
| Backend | Go 1.23 |
| Desktop Framework | Wails v2 |
| Frontend Framework | Vue 3 (Composition API) |
| Build Tool | Vite |
| CSS Framework | TailwindCSS 3 |
| Terminal Emulator | xterm.js |
| State Management | Pinia |
| Routing | Vue Router 4 |
| Internationalization | vue-i18n 9 |
| SSH Library | golang.org/x/crypto/ssh |
| SFTP Library | pkg/sftp |
| Encryption | Go crypto/aes + crypto/cipher |

---

## 📝 License

MIT License - See [LICENSE](LICENSE) for details.
