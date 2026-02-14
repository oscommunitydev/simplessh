<template>
  <div class="h-full flex flex-col">
    <!-- Tab bar -->
    <div class="flex items-center border-b min-h-[40px] bg-muted/40">
      <div class="flex items-center overflow-x-auto flex-1 scrollbar-hide">
        <div
          v-for="session in terminalStore.sessions"
          :key="session.id"
          class="flex items-center gap-2 px-3 py-2 text-sm cursor-pointer border-r min-w-[130px] max-w-[200px] transition-colors duration-100 group"
          :class="session.id === terminalStore.activeSessionId ? 'bg-background text-foreground' : 'text-muted-foreground hover:text-foreground hover:bg-background/50'"
          @click="terminalStore.setActiveSession(session.id)"
        >
          <span class="status-dot" :class="session.status"></span>
          <span class="truncate flex-1 text-xs font-medium">{{ session.serverName }}</span>
          <button
            @click.stop="closeTab(session.id)"
            class="opacity-0 group-hover:opacity-100 hover:text-destructive transition-all p-0.5 rounded-sm hover:bg-muted"
          >
            <svg class="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>
      </div>

      <!-- New Tab from connections -->
      <div class="flex items-center px-1.5 gap-1 border-l">
        <div class="relative">
          <button @click="showNewTabMenu = !showNewTabMenu" class="btn-icon h-7 w-7" :title="$t('terminal.newTab')">
            <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M12 4.5v15m7.5-7.5h-15" />
            </svg>
          </button>
          <!-- Dropdown list of connections -->
          <div v-if="showNewTabMenu" class="dropdown-menu right-0 top-full mt-1 w-52 p-1 max-h-60 overflow-y-auto">
            <div v-if="connections.length === 0" class="px-2 py-1.5 text-sm text-muted-foreground">
              {{ $t('connections.noConnections') }}
            </div>
            <button
              v-for="conn in connections"
              :key="conn.id"
              @click="connectTo(conn)"
              class="dropdown-item w-full gap-2"
            >
              <span class="w-5 h-5 rounded-sm flex items-center justify-center text-[9px] font-bold" :class="getAvatarColor(conn.name)">
                {{ conn.name.substring(0, 2).toUpperCase() }}
              </span>
              <span class="truncate">{{ conn.name }}</span>
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Terminal content -->
    <div class="flex-1 relative">
      <!-- No sessions -->
      <div v-if="terminalStore.sessions.length === 0" class="flex items-center justify-center h-full">
        <div class="text-center">
          <div class="w-12 h-12 mx-auto mb-4 rounded-lg bg-muted flex items-center justify-center">
            <svg class="w-6 h-6 text-muted-foreground" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
              <path stroke-linecap="round" stroke-linejoin="round" d="m6.75 7.5 3 2.25-3 2.25m4.5 0h3m-9 8.25h13.5A2.25 2.25 0 0 0 21 18V6a2.25 2.25 0 0 0-2.25-2.25H5.25A2.25 2.25 0 0 0 3 6v12a2.25 2.25 0 0 0 2.25 2.25Z"/>
            </svg>
          </div>
          <h3 class="text-sm font-medium mb-1">{{ $t('terminal.selectServer') }}</h3>
          <p class="text-muted-foreground text-xs max-w-xs">{{ $t('terminal.selectServerDesc') }}</p>
        </div>
      </div>

      <!-- Active terminal -->
      <div
        v-for="session in terminalStore.sessions"
        :key="'term-' + session.id"
        v-show="session.id === terminalStore.activeSessionId"
        class="h-full flex flex-col"
      >
        <!-- Terminal status bar -->
        <div class="flex items-center justify-between px-3 py-1 text-xs border-b bg-muted/30">
          <div class="flex items-center gap-2">
            <span class="flex items-center gap-1.5">
              <span class="status-dot" :class="session.status"></span>
              <span class="text-muted-foreground">{{ $t('terminal.' + session.status) }}</span>
            </span>
            <span class="text-border">·</span>
            <span class="text-muted-foreground">{{ session.serverName }}</span>
          </div>
          <div class="flex items-center gap-1">
            <button
              v-if="session.status === 'disconnected'"
              @click="reconnect(session)"
              class="btn-ghost h-6 px-2 text-xs"
            >
              {{ $t('terminal.reconnect') }}
            </button>
            <button
              v-if="session.status === 'connected'"
              @click="closeTab(session.id)"
              class="btn-ghost h-6 px-2 text-xs text-destructive"
            >
              {{ $t('terminal.disconnect') }}
            </button>
          </div>
        </div>

        <!-- xterm container -->
        <div
          :ref="el => setTermRef(session.id, el)"
          class="flex-1 terminal-container"
        ></div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, watch, nextTick, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import { WebLinksAddon } from '@xterm/addon-web-links'
import { SearchAddon } from '@xterm/addon-search'
import '@xterm/xterm/css/xterm.css'
import { useTerminalStore } from '../stores/terminal'
import { useConnectionStore } from '../stores/connections'
import { useSettingsStore } from '../stores/settings'
import { useNotifications } from '../composables/useNotifications'
import { EventsOn, EventsOff } from '../../wailsjs/runtime/runtime'
import { WriteSSH, ResizeSSH } from '../../wailsjs/go/main/App'

const { t } = useI18n()
const terminalStore = useTerminalStore()
const connectionStore = useConnectionStore()
const settingsStore = useSettingsStore()
const notifications = useNotifications()

const showNewTabMenu = ref(false)
const connections = computed(() => connectionStore.connections)
const terminals = {}
const fitAddons = {}
const termRefs = {}

function setTermRef(sessionId, el) {
  if (el) {
    termRefs[sessionId] = el
    if (!terminals[sessionId]) {
      nextTick(() => initTerminal(sessionId))
    }
  }
}

function getTerminalTheme() {
  const isDark = settingsStore.settings.theme !== 'light'
  if (isDark) {
    return {
      background: '#09090b',
      foreground: '#fafafa',
      cursor: '#fafafa',
      cursorAccent: '#09090b',
      selectionBackground: '#fafafa20',
      black: '#27272a',
      red: '#ef4444',
      green: '#22c55e',
      yellow: '#eab308',
      blue: '#3b82f6',
      magenta: '#a855f7',
      cyan: '#06b6d4',
      white: '#fafafa',
      brightBlack: '#52525b',
      brightRed: '#f87171',
      brightGreen: '#4ade80',
      brightYellow: '#facc15',
      brightBlue: '#60a5fa',
      brightMagenta: '#c084fc',
      brightCyan: '#22d3ee',
      brightWhite: '#ffffff',
    }
  }
  return {
    background: '#ffffff',
    foreground: '#09090b',
    cursor: '#09090b',
    cursorAccent: '#ffffff',
    selectionBackground: '#09090b15',
    black: '#09090b',
    red: '#dc2626',
    green: '#16a34a',
    yellow: '#ca8a04',
    blue: '#2563eb',
    magenta: '#9333ea',
    cyan: '#0891b2',
    white: '#fafafa',
    brightBlack: '#71717a',
    brightRed: '#ef4444',
    brightGreen: '#22c55e',
    brightYellow: '#eab308',
    brightBlue: '#3b82f6',
    brightMagenta: '#a855f7',
    brightCyan: '#06b6d4',
    brightWhite: '#ffffff',
  }
}

function initTerminal(sessionId) {
  if (terminals[sessionId]) return
  const el = termRefs[sessionId]
  if (!el) return

  const term = new Terminal({
    cursorBlink: true,
    cursorStyle: 'bar',
    fontSize: settingsStore.settings.fontSize || 14,
    fontFamily: settingsStore.settings.fontFamily || 'JetBrains Mono, Consolas, monospace',
    theme: getTerminalTheme(),
    allowTransparency: true,
    scrollback: 10000,
    tabStopWidth: 4,
  })

  const fitAddon = new FitAddon()
  const webLinksAddon = new WebLinksAddon()
  const searchAddon = new SearchAddon()

  term.loadAddon(fitAddon)
  term.loadAddon(webLinksAddon)
  term.loadAddon(searchAddon)

  term.open(el)

  // Fit after open
  setTimeout(() => {
    try {
      fitAddon.fit()
      const dims = fitAddon.proposeDimensions()
      if (dims) {
        ResizeSSH(sessionId, dims.cols, dims.rows).catch(() => {})
      }
    } catch (e) {}
  }, 100)

  // Handle input
  term.onData((data) => {
    const encoded = btoa(unescape(encodeURIComponent(data)))
    WriteSSH(sessionId, encoded).catch((err) => {
      console.error('Write error:', err)
    })
  })

  // Handle resize
  term.onResize(({ cols, rows }) => {
    ResizeSSH(sessionId, cols, rows).catch(() => {})
  })

  terminals[sessionId] = term
  fitAddons[sessionId] = fitAddon
}

function destroyTerminal(sessionId) {
  if (terminals[sessionId]) {
    terminals[sessionId].dispose()
    delete terminals[sessionId]
    delete fitAddons[sessionId]
    delete termRefs[sessionId]
  }
}

// Handle SSH output
function handleSSHOutput(data) {
  const term = terminals[data.sessionId]
  if (term && data.data) {
    try {
      const decoded = atob(data.data)
      term.write(decoded)
    } catch (e) {
      term.write(data.data)
    }
  }
}

// Handle SSH status changes
function handleSSHStatus(data) {
  if (data.status === 'disconnected') {
    const term = terminals[data.sessionId]
    if (term) {
      term.write('\r\n\x1b[31m--- Connection closed ---\x1b[0m\r\n')
    }
  }
}

async function connectTo(conn) {
  showNewTabMenu.value = false
  try {
    const sessionId = await terminalStore.connect(conn.id, conn.name)
    await nextTick()
    // Terminal will be initialized by setTermRef
  } catch (e) {
    notifications.error(t('connections.connectionFailed') + ': ' + e)
  }
}

async function closeTab(sessionId) {
  await terminalStore.disconnect(sessionId)
  destroyTerminal(sessionId)
}

async function reconnect(session) {
  destroyTerminal(session.id)
  terminalStore.removeSession(session.id)
  try {
    const newSessionId = await terminalStore.connect(session.serverId, session.serverName)
    notifications.success(t('terminal.connected'))
  } catch (e) {
    notifications.error(t('connections.connectionFailed') + ': ' + e)
  }
}

function getAvatarColor(name) {
  const colors = [
    'bg-secondary text-secondary-foreground',
    'bg-success/15 text-success',
    'bg-warning/15 text-warning',
    'bg-accent text-accent-foreground',
  ]
  const hash = (name || '').split('').reduce((acc, c) => acc + c.charCodeAt(0), 0)
  return colors[hash % colors.length]
}

// Handle window resize
let resizeTimeout = null
function handleWindowResize() {
  clearTimeout(resizeTimeout)
  resizeTimeout = setTimeout(() => {
    const activeId = terminalStore.activeSessionId
    if (activeId && fitAddons[activeId]) {
      try {
        fitAddons[activeId].fit()
      } catch (e) {}
    }
  }, 100)
}

// Watch for active session changes to fit terminal
watch(() => terminalStore.activeSessionId, (newId) => {
  if (newId) {
    nextTick(() => {
      setTimeout(() => {
        if (fitAddons[newId]) {
          try {
            fitAddons[newId].fit()
          } catch(e) {}
        }
      }, 50)
    })
  }
})

onMounted(() => {
  EventsOn('ssh:output', handleSSHOutput)
  EventsOn('ssh:status', handleSSHStatus)
  window.addEventListener('resize', handleWindowResize)

  // Close menu on outside click
  document.addEventListener('click', (e) => {
    if (!e.target.closest('[data-newtab]')) {
      showNewTabMenu.value = false
    }
  })
})

onUnmounted(() => {
  EventsOff('ssh:output')
  EventsOff('ssh:status')
  window.removeEventListener('resize', handleWindowResize)
})
</script>

<style scoped>
.scrollbar-hide::-webkit-scrollbar {
  display: none;
}

.terminal-container {
  background: hsl(var(--background));
}

.dark .terminal-container {
  background: #09090b;
}
</style>
