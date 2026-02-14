<template>
  <div class="h-full overflow-y-auto">
    <div class="max-w-2xl mx-auto px-6 py-6">
      <h1 class="text-lg font-semibold mb-6">{{ $t('settings.title') }}</h1>

      <!-- General -->
      <section class="card p-5 mb-4">
        <h2 class="text-xs font-medium text-muted-foreground uppercase tracking-wider mb-4">{{ $t('settings.general') }}</h2>
        
        <!-- Language -->
        <div class="flex items-center justify-between py-3 border-b">
          <label class="text-sm font-medium">{{ $t('settings.language') }}</label>
          <select v-model="settings.language" @change="handleSave" class="select-field w-auto min-w-[160px]">
            <option value="en">🇺🇸 English</option>
            <option value="ru">🇷🇺 Русский</option>
            <option value="uz">🇺🇿 O'zbekcha</option>
          </select>
        </div>

        <!-- Default Port -->
        <div class="flex items-center justify-between py-3 border-b">
          <label class="text-sm font-medium">{{ $t('settings.defaultPort') }}</label>
          <input v-model.number="settings.defaultPort" type="number" class="input-field w-24 text-center" @change="handleSave" />
        </div>

        <!-- Default Timeout -->
        <div class="flex items-center justify-between py-3 border-b">
          <label class="text-sm font-medium">{{ $t('settings.defaultTimeout') }}</label>
          <input v-model.number="settings.defaultTimeout" type="number" class="input-field w-24 text-center" @change="handleSave" />
        </div>

        <!-- Keep Alive -->
        <div class="flex items-center justify-between py-3 border-b">
          <label class="text-sm font-medium">{{ $t('settings.keepAlive') }}</label>
          <input v-model.number="settings.keepAlive" type="number" class="input-field w-24 text-center" @change="handleSave" />
        </div>

        <!-- Confirm on Delete -->
        <div class="flex items-center justify-between py-3">
          <label class="text-sm font-medium">{{ $t('settings.confirmOnDelete') }}</label>
          <button
            @click="settings.confirmOnDelete = !settings.confirmOnDelete; handleSave()"
            class="switch"
            :class="settings.confirmOnDelete ? 'bg-foreground' : 'bg-input'"
          >
            <div
              class="switch-thumb"
              :class="settings.confirmOnDelete ? 'translate-x-4' : 'translate-x-0'"
            />
          </button>
        </div>
      </section>

      <!-- Appearance -->
      <section class="card p-5 mb-4">
        <h2 class="text-xs font-medium text-muted-foreground uppercase tracking-wider mb-4">{{ $t('settings.appearance') }}</h2>
        
        <!-- Theme -->
        <div class="flex items-center justify-between py-3">
          <label class="text-sm font-medium">{{ $t('settings.theme') }}</label>
          <div class="flex border rounded-md p-0.5 bg-muted">
            <button
              v-for="theme in ['dark', 'light', 'system']"
              :key="theme"
              @click="settings.theme = theme; handleSave()"
              class="px-3 py-1 text-xs font-medium rounded-sm transition-all duration-150"
              :class="settings.theme === theme ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground'"
            >
              {{ $t('settings.' + theme) }}
            </button>
          </div>
        </div>
      </section>

      <!-- Terminal -->
      <section class="card p-5 mb-4">
        <h2 class="text-xs font-medium text-muted-foreground uppercase tracking-wider mb-4">{{ $t('settings.terminal') }}</h2>

        <!-- Font Size -->
        <div class="flex items-center justify-between py-3 border-b">
          <label class="text-sm font-medium">{{ $t('settings.fontSize') }}</label>
          <div class="flex items-center gap-1.5">
            <button @click="settings.fontSize = Math.max(8, settings.fontSize - 1); handleSave()" class="btn-icon h-7 w-7">
              <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M19.5 12h-15" />
              </svg>
            </button>
            <span class="text-sm font-mono w-8 text-center">{{ settings.fontSize }}</span>
            <button @click="settings.fontSize = Math.min(28, settings.fontSize + 1); handleSave()" class="btn-icon h-7 w-7">
              <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M12 4.5v15m7.5-7.5h-15" />
              </svg>
            </button>
          </div>
        </div>

        <!-- Font Family -->
        <div class="flex items-center justify-between py-3 border-b">
          <label class="text-sm font-medium">{{ $t('settings.fontFamily') }}</label>
          <select v-model="settings.fontFamily" @change="handleSave" class="select-field w-auto min-w-[200px]">
            <option value="JetBrains Mono, Consolas, monospace">JetBrains Mono</option>
            <option value="Fira Code, monospace">Fira Code</option>
            <option value="Consolas, monospace">Consolas</option>
            <option value="Courier New, monospace">Courier New</option>
            <option value="monospace">System Monospace</option>
          </select>
        </div>

        <!-- Session Logging -->
        <div class="flex items-center justify-between py-3 border-b">
          <label class="text-sm font-medium">{{ $t('settings.sessionLogging') }}</label>
          <button
            @click="settings.sessionLogging = !settings.sessionLogging; handleSave()"
            class="switch"
            :class="settings.sessionLogging ? 'bg-foreground' : 'bg-input'"
          >
            <div
              class="switch-thumb"
              :class="settings.sessionLogging ? 'translate-x-4' : 'translate-x-0'"
            />
          </button>
        </div>

        <!-- Log Directory -->
        <div v-if="settings.sessionLogging" class="flex items-center justify-between py-3">
          <label class="text-sm font-medium">{{ $t('settings.logDirectory') }}</label>
          <div class="flex gap-2">
            <input v-model="settings.logDirectory" type="text" class="input-field w-64 text-sm" />
            <button @click="browseLogDir" class="btn-outline btn-sm">{{ $t('form.browse') }}</button>
          </div>
        </div>
      </section>

      <!-- Font preview -->
      <section class="card p-5 mb-4">
        <h2 class="text-xs font-medium text-muted-foreground uppercase tracking-wider mb-3">Terminal Preview</h2>
        <div
          class="rounded-md border p-4 font-mono text-sm bg-muted/30"
          :style="{ fontFamily: settings.fontFamily, fontSize: settings.fontSize + 'px' }"
        >
          <div class="text-success">user@server</div>
          <div>$ ls -la</div>
          <div class="text-muted-foreground">drwxr-xr-x  5 user user 4096 Feb 14 10:00 .</div>
          <div class="text-muted-foreground">-rw-r--r--  1 user user  256 Feb 14 09:30 config.yml</div>
          <div>$ echo "SimpleSSH Terminal"</div>
          <div>SimpleSSH Terminal</div>
          <div class="text-success inline">$ </div>
          <span class="inline-block w-2 h-4 bg-foreground animate-pulse"></span>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup>
import { onMounted, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSettingsStore } from '../stores/settings'
import { useNotifications } from '../composables/useNotifications'
import { SelectDirectory } from '../../wailsjs/go/main/App'

const { t, locale } = useI18n()
const settingsStore = useSettingsStore()
const notifications = useNotifications()

const settings = reactive({ ...settingsStore.settings })

onMounted(() => {
  Object.assign(settings, settingsStore.settings)
})

watch(() => settingsStore.settings, (newSettings) => {
  Object.assign(settings, newSettings)
}, { deep: true })

let saveTimeout = null
async function handleSave() {
  clearTimeout(saveTimeout)
  saveTimeout = setTimeout(async () => {
    try {
      settingsStore.settings = { ...settings }
      await settingsStore.saveSettings()

      // Apply language change
      if (locale.value !== settings.language) {
        locale.value = settings.language
      }

      notifications.success(t('settings.saved'))
    } catch (e) {
      notifications.error(String(e))
    }
  }, 300)
}

async function browseLogDir() {
  try {
    const dir = await SelectDirectory()
    if (dir) {
      settings.logDirectory = dir
      handleSave()
    }
  } catch (e) {}
}
</script>
