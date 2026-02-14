<template>
  <div class="h-full flex flex-col">
    <!-- Header -->
    <header class="flex items-center justify-between px-6 h-14 border-b">
      <h1 class="text-lg font-semibold">{{ $t('sftp.title') }}</h1>
      <div class="flex items-center gap-2">
        <!-- Session selector -->
        <select v-model="selectedSessionId" class="select-field w-auto min-w-[180px] text-sm">
          <option value="">{{ $t('sftp.noConnection') }}</option>
          <option v-for="s in terminalStore.sessions.filter(s => s.status === 'connected')" :key="s.id" :value="s.id">
            {{ s.serverName }}
          </option>
        </select>
      </div>
    </header>

    <!-- No connection -->
    <div v-if="!selectedSessionId" class="flex items-center justify-center flex-1">
      <div class="text-center">
        <div class="w-12 h-12 mx-auto mb-3 rounded-lg bg-muted flex items-center justify-center">
          <svg class="w-6 h-6 text-muted-foreground" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
            <path stroke-linecap="round" stroke-linejoin="round" d="M2.25 12.75V12A2.25 2.25 0 014.5 9.75h15A2.25 2.25 0 0121.75 12v.75m-8.69-6.44l-2.12-2.12a1.5 1.5 0 00-1.061-.44H4.5A2.25 2.25 0 002.25 6v12a2.25 2.25 0 002.25 2.25h15A2.25 2.25 0 0021.75 18V9a2.25 2.25 0 00-2.25-2.25h-5.379a1.5 1.5 0 01-1.06-.44z" />
          </svg>
        </div>
        <p class="text-muted-foreground text-sm">{{ $t('sftp.noConnection') }}</p>
      </div>
    </div>

    <!-- File browser -->
    <template v-else>
      <!-- Path bar -->
      <div class="flex items-center gap-1.5 px-4 py-2 border-b bg-muted/30">
        <button @click="goHome" class="btn-icon h-7 w-7" :title="$t('sftp.home')">
          <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round" d="m2.25 12 8.954-8.955c.44-.439 1.152-.439 1.591 0L21.75 12M4.5 9.75v10.125c0 .621.504 1.125 1.125 1.125H9.75v-4.875c0-.621.504-1.125 1.125-1.125h2.25c.621 0 1.125.504 1.125 1.125V21h4.125c.621 0 1.125-.504 1.125-1.125V9.75M8.25 21h8.25" />
          </svg>
        </button>
        <button @click="goBack" class="btn-icon h-7 w-7" :disabled="pathHistory.length <= 1" :title="$t('sftp.back')">
          <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round" d="M10.5 19.5L3 12m0 0l7.5-7.5M3 12h18" />
          </svg>
        </button>
        <button @click="refreshDir" class="btn-icon h-7 w-7" :title="$t('sftp.refresh')">
          <svg class="w-3.5 h-3.5" :class="{ 'animate-spin': loading }" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round" d="M16.023 9.348h4.992v-.001M2.985 19.644v-4.992m0 0h4.992m-4.993 0l3.181 3.183a8.25 8.25 0 0013.803-3.7M4.031 9.865a8.25 8.25 0 0113.803-3.7l3.181 3.182M2.985 19.644l3.181-3.183" />
          </svg>
        </button>

        <div class="separator-v h-5 mx-0.5"></div>

        <!-- Path breadcrumb -->
        <div class="flex-1 flex items-center bg-muted/50 rounded-md px-2.5 py-1 text-sm overflow-x-auto">
          <span
            v-for="(part, i) in pathParts"
            :key="i"
            class="flex items-center"
          >
            <button @click="navigateToPathPart(i)" class="text-muted-foreground hover:text-foreground transition-colors text-xs">
              {{ part || '/' }}
            </button>
            <span v-if="i < pathParts.length - 1" class="text-muted-foreground/40 mx-0.5 text-xs">/</span>
          </span>
        </div>

        <div class="separator-v h-5 mx-0.5"></div>

        <!-- Actions -->
        <button @click="handleUpload" class="btn-icon h-7 w-7" :title="$t('sftp.upload')">
          <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round" d="M3 16.5v2.25A2.25 2.25 0 005.25 21h13.5A2.25 2.25 0 0021 18.75V16.5m-13.5-9L12 3m0 0l4.5 4.5M12 3v13.5" />
          </svg>
        </button>
        <button @click="showNewFolderDialog = true" class="btn-icon h-7 w-7" :title="$t('sftp.newFolder')">
          <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round" d="M12 10.5v6m3-3H9m4.06-7.19l-2.12-2.12a1.5 1.5 0 00-1.061-.44H4.5A2.25 2.25 0 002.25 6v12a2.25 2.25 0 002.25 2.25h15A2.25 2.25 0 0021.75 18V9a2.25 2.25 0 00-2.25-2.25h-5.379a1.5 1.5 0 01-1.06-.44z" />
          </svg>
        </button>
      </div>

      <!-- File list -->
      <div
        class="flex-1 overflow-y-auto relative"
        @dragover.prevent="isDragging = true"
        @dragleave="isDragging = false"
        @drop.prevent="handleDrop"
      >
        <!-- Drag overlay -->
        <div v-if="isDragging" class="absolute inset-0 bg-primary/5 border-2 border-dashed border-primary/30 z-10 flex items-center justify-center rounded-md m-2">
          <div class="text-center">
            <svg class="w-8 h-8 text-primary mx-auto mb-2" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
              <path stroke-linecap="round" stroke-linejoin="round" d="M3 16.5v2.25A2.25 2.25 0 005.25 21h13.5A2.25 2.25 0 0021 18.75V16.5m-13.5-9L12 3m0 0l4.5 4.5M12 3v13.5" />
            </svg>
            <p class="text-sm font-medium">{{ $t('sftp.dragDrop') }}</p>
          </div>
        </div>

        <!-- Loading -->
        <div v-if="loading" class="flex items-center justify-center py-12">
          <svg class="w-5 h-5 text-muted-foreground animate-spin" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
          </svg>
        </div>

        <!-- Table -->
        <table v-else-if="files.length > 0" class="w-full">
          <thead class="sticky top-0 bg-background border-b">
            <tr class="text-left text-xs text-muted-foreground">
              <th class="px-4 py-2 font-medium">{{ $t('sftp.name') }}</th>
              <th class="px-3 py-2 font-medium w-24">{{ $t('sftp.size') }}</th>
              <th class="px-3 py-2 font-medium w-40">{{ $t('sftp.modified') }}</th>
              <th class="px-3 py-2 font-medium w-28">{{ $t('sftp.permissions') }}</th>
              <th class="px-3 py-2 font-medium w-20">{{ $t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="file in files"
              :key="file.path"
              class="border-b hover:bg-muted/50 transition-colors group cursor-pointer"
              @dblclick="file.isDir ? navigateTo(file.path) : editFile(file)"
            >
              <td class="px-4 py-2">
                <div class="flex items-center gap-2.5">
                  <!-- Icon -->
                  <div v-if="file.isDir" class="text-warning">
                    <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M2.25 12.75V12A2.25 2.25 0 014.5 9.75h15A2.25 2.25 0 0121.75 12v.75m-8.69-6.44l-2.12-2.12a1.5 1.5 0 00-1.061-.44H4.5A2.25 2.25 0 002.25 6v12a2.25 2.25 0 002.25 2.25h15A2.25 2.25 0 0021.75 18V9a2.25 2.25 0 00-2.25-2.25h-5.379a1.5 1.5 0 01-1.06-.44z" />
                    </svg>
                  </div>
                  <div v-else class="text-muted-foreground">
                    <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M19.5 14.25v-2.625a3.375 3.375 0 00-3.375-3.375h-1.5A1.125 1.125 0 0113.5 7.125v-1.5a3.375 3.375 0 00-3.375-3.375H8.25m2.25 0H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 00-9-9z" />
                    </svg>
                  </div>
                  <span class="text-sm">{{ file.name }}</span>
                </div>
              </td>
              <td class="px-3 py-2 text-xs text-muted-foreground">
                {{ file.isDir ? '-' : formatSize(file.size) }}
              </td>
              <td class="px-3 py-2 text-xs text-muted-foreground">
                {{ formatDate(file.modTime) }}
              </td>
              <td class="px-3 py-2 text-xs text-muted-foreground font-mono">
                {{ file.permissions }}
              </td>
              <td class="px-3 py-2">
                <div class="flex items-center gap-0.5 opacity-0 group-hover:opacity-100 transition-opacity">
                  <button v-if="!file.isDir" @click.stop="handleDownload(file)" class="btn-icon h-6 w-6" :title="$t('sftp.download')">
                    <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M3 16.5v2.25A2.25 2.25 0 005.25 21h13.5A2.25 2.25 0 0021 18.75V16.5M16.5 12L12 16.5m0 0L7.5 12m4.5 4.5V3" />
                    </svg>
                  </button>
                  <button @click.stop="startRename(file)" class="btn-icon h-6 w-6" :title="$t('sftp.rename')">
                    <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                      <path stroke-linecap="round" stroke-linejoin="round" d="m16.862 4.487 1.687-1.688a1.875 1.875 0 1 1 2.652 2.652L10.582 16.07a4.5 4.5 0 0 1-1.897 1.13L6 18l.8-2.685a4.5 4.5 0 0 1 1.13-1.897l8.932-8.931Z" />
                    </svg>
                  </button>
                  <button @click.stop="confirmDeleteFile(file)" class="btn-icon h-6 w-6 text-destructive" :title="$t('sftp.delete')">
                    <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                      <path stroke-linecap="round" stroke-linejoin="round" d="m14.74 9-.346 9m-4.788 0L9.26 9m9.968-3.21c.342.052.682.107 1.022.166m-1.022-.165L18.16 19.673a2.25 2.25 0 0 1-2.244 2.077H8.084a2.25 2.25 0 0 1-2.244-2.077L4.772 5.79m14.456 0a48.108 48.108 0 0 0-3.478-.397m-12 .562c.34-.059.68-.114 1.022-.165m0 0a48.11 48.11 0 0 1 3.478-.397m7.5 0v-.916c0-1.18-.91-2.164-2.09-2.201a51.964 51.964 0 0 0-3.32 0c-1.18.037-2.09 1.022-2.09 2.201v.916m7.5 0a48.667 48.667 0 0 0-7.5 0" />
                    </svg>
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>

        <!-- Empty -->
        <div v-else class="flex items-center justify-center py-12">
          <p class="text-muted-foreground text-sm">{{ $t('sftp.emptyDir') }}</p>
        </div>
      </div>
    </template>

    <!-- New folder dialog -->
    <div v-if="showNewFolderDialog" class="modal-overlay" @click.self="showNewFolderDialog = false">
      <div class="modal-content max-w-sm">
        <h3 class="text-lg font-semibold mb-1">{{ $t('sftp.newFolder') }}</h3>
        <p class="text-muted-foreground text-sm mb-4">Enter the name for the new folder.</p>
        <input v-model="newFolderName" type="text" class="input-field mb-4" :placeholder="$t('sftp.newFolderName')" @keyup.enter="createFolder" autofocus />
        <div class="flex justify-end gap-2">
          <button @click="showNewFolderDialog = false" class="btn-outline btn-sm">{{ $t('common.cancel') }}</button>
          <button @click="createFolder" class="btn-primary btn-sm">{{ $t('common.confirm') }}</button>
        </div>
      </div>
    </div>

    <!-- Rename dialog -->
    <div v-if="showRenameDialog" class="modal-overlay" @click.self="showRenameDialog = false">
      <div class="modal-content max-w-sm">
        <h3 class="text-lg font-semibold mb-1">{{ $t('sftp.rename') }}</h3>
        <p class="text-muted-foreground text-sm mb-4">Enter the new name.</p>
        <input v-model="renameName" type="text" class="input-field mb-4" :placeholder="$t('sftp.renameTo')" @keyup.enter="doRename" autofocus />
        <div class="flex justify-end gap-2">
          <button @click="showRenameDialog = false" class="btn-outline btn-sm">{{ $t('common.cancel') }}</button>
          <button @click="doRename" class="btn-primary btn-sm">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- Delete confirm dialog -->
    <div v-if="showDeleteDialog" class="modal-overlay" @click.self="showDeleteDialog = false">
      <div class="modal-content max-w-sm">
        <h3 class="text-lg font-semibold mb-1">{{ $t('sftp.confirmDelete') }}</h3>
        <p class="text-muted-foreground text-sm mb-4">{{ deletingFile?.name }}</p>
        <div class="flex justify-end gap-2">
          <button @click="showDeleteDialog = false" class="btn-outline btn-sm">{{ $t('common.cancel') }}</button>
          <button @click="doDelete" class="btn-destructive btn-sm">{{ $t('common.delete') }}</button>
        </div>
      </div>
    </div>

    <!-- File editor dialog -->
    <div v-if="showEditor" class="modal-overlay" @click.self="showEditor = false">
      <div class="modal-content max-w-3xl max-h-[80vh] flex flex-col">
        <div class="flex items-center justify-between mb-4">
          <h3 class="text-lg font-semibold">{{ $t('sftp.editFile') }}: <span class="font-mono text-sm text-muted-foreground">{{ editingFileName }}</span></h3>
          <button @click="showEditor = false" class="btn-icon h-7 w-7">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>
        <textarea v-model="editorContent" class="input-field flex-1 font-mono text-sm resize-none min-h-[300px]" spellcheck="false" />
        <div class="flex justify-end gap-2 mt-4">
          <button @click="showEditor = false" class="btn-outline btn-sm">{{ $t('common.cancel') }}</button>
          <button @click="saveEditedFile" class="btn-primary btn-sm">{{ $t('sftp.saveFile') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTerminalStore } from '../stores/terminal'
import { useNotifications } from '../composables/useNotifications'
import {
  SFTPListDirectory, SFTPGetHomeDir, SFTPDownloadFile, SFTPUploadFile,
  SFTPDeleteFile, SFTPCreateDirectory, SFTPRename, SFTPReadFile, SFTPWriteFile, SFTPUploadData
} from '../../wailsjs/go/main/App'

const { t } = useI18n()
const terminalStore = useTerminalStore()
const notifications = useNotifications()

const selectedSessionId = ref('')
const currentPath = ref('/')
const files = ref([])
const loading = ref(false)
const isDragging = ref(false)
const pathHistory = ref([])

// Dialogs
const showNewFolderDialog = ref(false)
const newFolderName = ref('')
const showRenameDialog = ref(false)
const renameName = ref('')
const renamingFile = ref(null)
const showDeleteDialog = ref(false)
const deletingFile = ref(null)
const showEditor = ref(false)
const editorContent = ref('')
const editingFileName = ref('')
const editingFilePath = ref('')

// Auto-select first connected session
watch(() => terminalStore.sessions, (sessions) => {
  if (!selectedSessionId.value) {
    const connected = sessions.find(s => s.status === 'connected')
    if (connected) selectedSessionId.value = connected.id
  }
}, { immediate: true })

watch(selectedSessionId, async (id) => {
  if (id) {
    try {
      const home = await SFTPGetHomeDir(id)
      currentPath.value = home
      pathHistory.value = [home]
      await loadFiles()
    } catch (e) {
      notifications.error(String(e))
    }
  }
})

const pathParts = computed(() => {
  if (!currentPath.value) return ['/']
  return currentPath.value.split('/').filter((_, i) => i === 0 || _)
})

async function loadFiles() {
  if (!selectedSessionId.value) return
  loading.value = true
  try {
    files.value = await SFTPListDirectory(selectedSessionId.value, currentPath.value)
  } catch (e) {
    notifications.error(String(e))
    files.value = []
  } finally {
    loading.value = false
  }
}

function navigateTo(path) {
  currentPath.value = path
  pathHistory.value.push(path)
  loadFiles()
}

function navigateToPathPart(index) {
  const parts = currentPath.value.split('/').filter((_, i) => i === 0 || _)
  const path = '/' + parts.slice(1, index + 1).join('/')
  navigateTo(path || '/')
}

async function goHome() {
  try {
    const home = await SFTPGetHomeDir(selectedSessionId.value)
    navigateTo(home)
  } catch {
    navigateTo('/')
  }
}

function goBack() {
  if (pathHistory.value.length > 1) {
    pathHistory.value.pop()
    currentPath.value = pathHistory.value[pathHistory.value.length - 1]
    loadFiles()
  }
}

function refreshDir() {
  loadFiles()
}

async function handleUpload() {
  try {
    await SFTPUploadFile(selectedSessionId.value, currentPath.value)
    notifications.success(t('sftp.completed'))
    await loadFiles()
  } catch (e) {
    if (!String(e).includes('cancelled')) {
      notifications.error(String(e))
    }
  }
}

async function handleDownload(file) {
  try {
    await SFTPDownloadFile(selectedSessionId.value, file.path)
    notifications.success(t('sftp.completed'))
  } catch (e) {
    if (!String(e).includes('cancelled')) {
      notifications.error(String(e))
    }
  }
}

async function handleDrop(event) {
  isDragging.value = false
  const droppedFiles = event.dataTransfer.files
  if (!droppedFiles.length || !selectedSessionId.value) return

  for (const file of droppedFiles) {
    const reader = new FileReader()
    reader.onload = async (e) => {
      const base64 = btoa(String.fromCharCode(...new Uint8Array(e.target.result)))
      try {
        await SFTPUploadData(selectedSessionId.value, currentPath.value, file.name, base64)
        notifications.success(file.name + ' ' + t('sftp.completed'))
        await loadFiles()
      } catch (err) {
        notifications.error(file.name + ': ' + String(err))
      }
    }
    reader.readAsArrayBuffer(file)
  }
}

function startRename(file) {
  renamingFile.value = file
  renameName.value = file.name
  showRenameDialog.value = true
}

async function doRename() {
  if (!renamingFile.value || !renameName.value) return
  const dir = renamingFile.value.path.substring(0, renamingFile.value.path.lastIndexOf('/'))
  const newPath = dir + '/' + renameName.value
  try {
    await SFTPRename(selectedSessionId.value, renamingFile.value.path, newPath)
    notifications.success(t('common.success'))
    showRenameDialog.value = false
    await loadFiles()
  } catch (e) {
    notifications.error(String(e))
  }
}

function confirmDeleteFile(file) {
  deletingFile.value = file
  showDeleteDialog.value = true
}

async function doDelete() {
  if (!deletingFile.value) return
  try {
    await SFTPDeleteFile(selectedSessionId.value, deletingFile.value.path)
    notifications.success(t('common.success'))
    showDeleteDialog.value = false
    await loadFiles()
  } catch (e) {
    notifications.error(String(e))
  }
}

async function createFolder() {
  if (!newFolderName.value) return
  const path = currentPath.value + '/' + newFolderName.value
  try {
    await SFTPCreateDirectory(selectedSessionId.value, path)
    notifications.success(t('common.success'))
    showNewFolderDialog.value = false
    newFolderName.value = ''
    await loadFiles()
  } catch (e) {
    notifications.error(String(e))
  }
}

async function editFile(file) {
  try {
    loading.value = true
    const content = await SFTPReadFile(selectedSessionId.value, file.path)
    editorContent.value = content
    editingFileName.value = file.name
    editingFilePath.value = file.path
    showEditor.value = true
  } catch (e) {
    notifications.error(String(e))
  } finally {
    loading.value = false
  }
}

async function saveEditedFile() {
  try {
    await SFTPWriteFile(selectedSessionId.value, editingFilePath.value, editorContent.value)
    notifications.success(t('common.success'))
    showEditor.value = false
  } catch (e) {
    notifications.error(String(e))
  }
}

function formatSize(bytes) {
  if (!bytes) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let i = 0
  while (bytes >= 1024 && i < units.length - 1) {
    bytes /= 1024
    i++
  }
  return bytes.toFixed(i > 0 ? 1 : 0) + ' ' + units[i]
}

function formatDate(dateStr) {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return d.toLocaleDateString() + ' ' + d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
}
</script>
