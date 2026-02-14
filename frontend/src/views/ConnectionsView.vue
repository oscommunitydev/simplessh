<template>
  <div class="h-full flex flex-col">
    <!-- Header -->
    <header class="flex items-center justify-between px-6 h-14 border-b">
      <div>
        <h1 class="text-lg font-semibold">{{ $t('connections.title') }}</h1>
        <p class="text-xs text-muted-foreground">{{ filteredConnections.length }} {{ $t('nav.connections').toLowerCase() }}</p>
      </div>
      <button @click="showModal = true" class="btn-primary btn-sm gap-1.5">
        <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
          <path stroke-linecap="round" stroke-linejoin="round" d="M12 4.5v15m7.5-7.5h-15" />
        </svg>
        {{ $t('connections.add') }}
      </button>
    </header>

    <!-- Toolbar -->
    <div class="flex items-center gap-3 px-6 py-2.5 border-b">
      <!-- Search -->
      <div class="relative flex-1 max-w-sm">
        <svg class="absolute left-2.5 top-1/2 -translate-y-1/2 w-4 h-4 text-muted-foreground" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
          <path stroke-linecap="round" stroke-linejoin="round" d="m21 21-5.197-5.197m0 0A7.5 7.5 0 1 0 5.196 5.196a7.5 7.5 0 0 0 10.607 10.607Z" />
        </svg>
        <input
          v-model="connectionStore.searchQuery"
          type="text"
          class="input-field pl-8"
          :placeholder="$t('connections.search')"
        />
      </div>

      <!-- Group filter -->
      <select v-model="connectionStore.selectedGroup" class="select-field w-auto min-w-[140px]">
        <option value="all">{{ $t('connections.allGroups') }}</option>
        <option value="ungrouped">{{ $t('connections.ungrouped') }}</option>
        <option v-for="g in connectionStore.groups" :key="g" :value="g">{{ g }}</option>
      </select>
    </div>

    <!-- Content -->
    <div class="flex-1 overflow-y-auto p-6">
      <!-- Loading -->
      <div v-if="connectionStore.loading" class="flex items-center justify-center h-full">
        <div class="flex flex-col items-center gap-2">
          <svg class="w-6 h-6 text-muted-foreground animate-spin" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
          </svg>
          <p class="text-muted-foreground text-sm">{{ $t('common.loading') }}</p>
        </div>
      </div>

      <!-- Empty state -->
      <div v-else-if="filteredConnections.length === 0" class="flex items-center justify-center h-full">
        <div class="text-center">
          <div class="w-12 h-12 mx-auto mb-3 rounded-lg bg-muted flex items-center justify-center">
            <svg class="w-6 h-6 text-muted-foreground" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
              <path stroke-linecap="round" stroke-linejoin="round" d="M5.25 14.25h13.5m-13.5 0a3 3 0 01-3-3m3 3a3 3 0 100 6h13.5a3 3 0 100-6m-16.5-3a3 3 0 013-3h13.5a3 3 0 013 3m-19.5 0a4.5 4.5 0 01.9-2.7L5.737 5.1a3.375 3.375 0 012.7-1.35h7.126c1.062 0 2.062.5 2.7 1.35l2.587 3.45a4.5 4.5 0 01.9 2.7m0 0a3 3 0 01-3 3m0 3h.008v.008h-.008v-.008zm0-6h.008v.008h-.008v-.008zm-3 6h.008v.008h-.008v-.008zm0-6h.008v.008h-.008v-.008z" />
            </svg>
          </div>
          <h3 class="text-sm font-medium mb-1">{{ $t('connections.noConnections') }}</h3>
          <p class="text-muted-foreground text-xs mb-3">{{ $t('connections.noConnectionsDesc') }}</p>
          <button @click="showModal = true" class="btn-primary btn-sm">{{ $t('connections.add') }}</button>
        </div>
      </div>

      <!-- Connection grid -->
      <div v-else class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-3">
        <div
          v-for="conn in filteredConnections"
          :key="conn.id"
          class="card p-4 hover:shadow-md transition-shadow group cursor-pointer"
          @dblclick="quickConnect(conn)"
        >
          <!-- Top row -->
          <div class="flex items-start justify-between mb-3">
            <div class="flex items-center gap-3">
              <div class="w-9 h-9 rounded-md flex items-center justify-center text-xs font-bold" :class="getAvatarColor(conn.name)">
                {{ getInitials(conn.name) }}
              </div>
              <div>
                <h3 class="font-medium text-sm leading-tight">{{ conn.name }}</h3>
                <p class="text-xs text-muted-foreground mt-0.5 font-mono">{{ conn.username }}@{{ conn.host }}:{{ conn.port }}</p>
              </div>
            </div>
            <!-- Actions menu -->
            <div class="relative">
              <button @click.stop="toggleMenu(conn.id)" class="btn-icon h-7 w-7 opacity-0 group-hover:opacity-100 transition-opacity">
                <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M12 6.75a.75.75 0 110-1.5.75.75 0 010 1.5zM12 12.75a.75.75 0 110-1.5.75.75 0 010 1.5zM12 18.75a.75.75 0 110-1.5.75.75 0 010 1.5z" />
                </svg>
              </button>
              <!-- Dropdown -->
              <div v-if="activeMenu === conn.id" class="dropdown-menu right-0 top-8 w-40 p-1">
                <button @click="editConnection(conn)" class="dropdown-item w-full gap-2">
                  <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                    <path stroke-linecap="round" stroke-linejoin="round" d="m16.862 4.487 1.687-1.688a1.875 1.875 0 1 1 2.652 2.652L10.582 16.07a4.5 4.5 0 0 1-1.897 1.13L6 18l.8-2.685a4.5 4.5 0 0 1 1.13-1.897l8.932-8.931Z" />
                  </svg>
                  {{ $t('connections.edit') }}
                </button>
                <button @click="handleDuplicate(conn.id)" class="dropdown-item w-full gap-2">
                  <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M15.75 17.25v3.375c0 .621-.504 1.125-1.125 1.125h-9.75a1.125 1.125 0 0 1-1.125-1.125V7.875c0-.621.504-1.125 1.125-1.125H6.75a9.06 9.06 0 0 1 1.5.124m7.5 10.376h3.375c.621 0 1.125-.504 1.125-1.125V11.25c0-4.46-3.243-8.161-7.5-8.876a9.06 9.06 0 0 0-1.5-.124H9.375c-.621 0-1.125.504-1.125 1.125v3.5m7.5 10.375H9.375a1.125 1.125 0 0 1-1.125-1.125v-9.25m12 6.625v-1.875a3.375 3.375 0 0 0-3.375-3.375h-1.5a1.125 1.125 0 0 1-1.125-1.125v-1.5a3.375 3.375 0 0 0-3.375-3.375H9.75" />
                  </svg>
                  {{ $t('connections.duplicate') }}
                </button>
                <div class="dropdown-separator"></div>
                <button @click="handleDelete(conn.id)" class="dropdown-item w-full gap-2 text-destructive">
                  <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                    <path stroke-linecap="round" stroke-linejoin="round" d="m14.74 9-.346 9m-4.788 0L9.26 9m9.968-3.21c.342.052.682.107 1.022.166m-1.022-.165L18.16 19.673a2.25 2.25 0 0 1-2.244 2.077H8.084a2.25 2.25 0 0 1-2.244-2.077L4.772 5.79m14.456 0a48.108 48.108 0 0 0-3.478-.397m-12 .562c.34-.059.68-.114 1.022-.165m0 0a48.11 48.11 0 0 1 3.478-.397m7.5 0v-.916c0-1.18-.91-2.164-2.09-2.201a51.964 51.964 0 0 0-3.32 0c-1.18.037-2.09 1.022-2.09 2.201v.916m7.5 0a48.667 48.667 0 0 0-7.5 0" />
                  </svg>
                  {{ $t('connections.delete') }}
                </button>
              </div>
            </div>
          </div>

          <!-- Info -->
          <div class="flex items-center gap-1.5 flex-wrap mb-3">
            <span v-if="conn.group" class="badge badge-secondary">{{ conn.group }}</span>
            <span v-if="conn.authType === 'privatekey'" class="badge badge-outline gap-1">
              <svg class="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M15.75 5.25a3 3 0 013 3m3 0a6 6 0 01-7.029 5.912c-.563-.097-1.159.026-1.563.43L10.5 17.25H8.25v2.25H6v2.25H2.25v-2.818c0-.597.237-1.17.659-1.591l6.499-6.499c.404-.404.527-1 .43-1.563A6 6 0 1121.75 8.25z" />
              </svg>
              Key
            </span>
            <span v-for="tag in (conn.tags || []).slice(0, 3)" :key="tag" class="badge badge-outline">
              {{ tag }}
            </span>
          </div>

          <!-- Footer -->
          <div class="flex items-center justify-between">
            <span class="text-xs text-muted-foreground">
              {{ conn.lastConnectedAt ? $t('connections.lastConnected') + ': ' + formatDate(conn.lastConnectedAt) : $t('connections.never') }}
            </span>
            <button @click="quickConnect(conn)" class="btn-primary btn-sm h-7 text-xs">
              {{ $t('connections.connect') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Connection Modal -->
    <ConnectionModal
      v-if="showModal"
      :connection="editingConnection"
      @close="closeModal"
      @saved="handleSaved"
    />

    <!-- Delete Confirmation -->
    <div v-if="showDeleteConfirm" class="modal-overlay" @click.self="showDeleteConfirm = false">
      <div class="modal-content max-w-sm">
        <h3 class="text-lg font-semibold mb-1">{{ $t('connections.confirmDelete') }}</h3>
        <p class="text-muted-foreground text-sm mb-4">{{ $t('connections.confirmDeleteDesc') }}</p>
        <div class="flex justify-end gap-2">
          <button @click="showDeleteConfirm = false" class="btn-outline btn-sm">{{ $t('common.cancel') }}</button>
          <button @click="confirmDelete" class="btn-destructive btn-sm">{{ $t('common.delete') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useConnectionStore } from '../stores/connections'
import { useTerminalStore } from '../stores/terminal'
import { useNotifications } from '../composables/useNotifications'
import ConnectionModal from '../components/ConnectionModal.vue'

const router = useRouter()
const { t } = useI18n()
const connectionStore = useConnectionStore()
const terminalStore = useTerminalStore()
const notifications = useNotifications()

const showModal = ref(false)
const editingConnection = ref(null)
const activeMenu = ref(null)
const showDeleteConfirm = ref(false)
const deletingId = ref(null)

const filteredConnections = computed(() => connectionStore.filteredConnections)

function getInitials(name) {
  return (name || 'S').substring(0, 2).toUpperCase()
}

function getAvatarColor(name) {
  const colors = [
    'bg-secondary text-secondary-foreground',
    'bg-success/15 text-success',
    'bg-warning/15 text-warning',
    'bg-destructive/10 text-destructive',
    'bg-accent text-accent-foreground',
    'bg-muted text-muted-foreground',
  ]
  const hash = (name || '').split('').reduce((acc, c) => acc + c.charCodeAt(0), 0)
  return colors[hash % colors.length]
}

function formatDate(dateStr) {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return d.toLocaleDateString() + ' ' + d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
}

function toggleMenu(id) {
  activeMenu.value = activeMenu.value === id ? null : id
}

function editConnection(conn) {
  activeMenu.value = null
  editingConnection.value = conn
  showModal.value = true
}

function closeModal() {
  showModal.value = false
  editingConnection.value = null
}

function handleSaved() {
  closeModal()
}

async function handleDuplicate(id) {
  activeMenu.value = null
  try {
    await connectionStore.duplicateConnection(id)
    notifications.success(t('connections.duplicated'))
  } catch (e) {
    notifications.error(String(e))
  }
}

function handleDelete(id) {
  activeMenu.value = null
  deletingId.value = id
  showDeleteConfirm.value = true
}

async function confirmDelete() {
  try {
    await connectionStore.deleteConnection(deletingId.value)
    notifications.success(t('connections.deleted'))
  } catch (e) {
    notifications.error(String(e))
  }
  showDeleteConfirm.value = false
  deletingId.value = null
}

async function quickConnect(conn) {
  try {
    await terminalStore.connect(conn.id, conn.name)
    router.push({ name: 'terminal' })
  } catch (e) {
    notifications.error(t('connections.connectionFailed') + ': ' + e)
  }
}

// Close menu on outside click
document.addEventListener('click', () => {
  activeMenu.value = null
})
</script>
