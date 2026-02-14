<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content max-w-xl max-h-[85vh] overflow-y-auto">
      <!-- Header -->
      <div class="flex items-center justify-between mb-5">
        <h2 class="text-lg font-semibold">
          {{ isEdit ? $t('connections.edit') : $t('connections.add') }}
        </h2>
        <button @click="$emit('close')" class="btn-icon h-7 w-7">
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>
      </div>

      <!-- Form -->
      <form @submit.prevent="handleSubmit" class="space-y-4">
        <!-- Name -->
        <div>
          <label class="input-label">{{ $t('form.name') }}</label>
          <input v-model="form.name" type="text" class="input-field" :placeholder="$t('form.namePlaceholder')" />
        </div>

        <!-- Host & Port -->
        <div class="grid grid-cols-3 gap-3">
          <div class="col-span-2">
            <label class="input-label">{{ $t('form.host') }} *</label>
            <input v-model="form.host" type="text" class="input-field" :placeholder="$t('form.hostPlaceholder')" required />
          </div>
          <div>
            <label class="input-label">{{ $t('form.port') }}</label>
            <input v-model.number="form.port" type="number" class="input-field" placeholder="22" />
          </div>
        </div>

        <!-- Username -->
        <div>
          <label class="input-label">{{ $t('form.username') }} *</label>
          <input v-model="form.username" type="text" class="input-field" :placeholder="$t('form.usernamePlaceholder')" required />
        </div>

        <!-- Auth Type -->
        <div>
          <label class="input-label">{{ $t('form.authType') }}</label>
          <select v-model="form.authType" class="select-field">
            <option value="password">{{ $t('form.password') }}</option>
            <option value="privatekey">{{ $t('form.privateKey') }}</option>
          </select>
        </div>

        <!-- Password -->
        <div v-if="form.authType === 'password'">
          <label class="input-label">{{ $t('form.password') }}</label>
          <div class="relative">
            <input
              v-model="form.password"
              :type="showPassword ? 'text' : 'password'"
              class="input-field pr-9"
              :placeholder="$t('form.passwordPlaceholder')"
            />
            <button type="button" @click="showPassword = !showPassword" class="absolute right-1 top-1/2 -translate-y-1/2 btn-icon h-7 w-7">
              <svg v-if="showPassword" class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M3.98 8.223A10.477 10.477 0 001.934 12C3.226 16.338 7.244 19.5 12 19.5c.993 0 1.953-.138 2.863-.395M6.228 6.228A10.45 10.45 0 0112 4.5c4.756 0 8.773 3.162 10.065 7.498a10.523 10.523 0 01-4.293 5.774M6.228 6.228L3 3m3.228 3.228l3.65 3.65m7.894 7.894L21 21m-3.228-3.228l-3.65-3.65m0 0a3 3 0 10-4.243-4.243m4.242 4.242L9.88 9.88" />
              </svg>
              <svg v-else class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M2.036 12.322a1.012 1.012 0 010-.639C3.423 7.51 7.36 4.5 12 4.5c4.638 0 8.573 3.007 9.963 7.178.07.207.07.431 0 .639C20.577 16.49 16.64 19.5 12 19.5c-4.638 0-8.573-3.007-9.963-7.178z" />
                <path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
              </svg>
            </button>
          </div>
        </div>

        <!-- Private Key -->
        <template v-if="form.authType === 'privatekey'">
          <div>
            <label class="input-label">{{ $t('form.keyPath') }} *</label>
            <div class="flex gap-2">
              <input v-model="form.keyPath" type="text" class="input-field flex-1" :placeholder="$t('form.keyPathPlaceholder')" />
              <button type="button" @click="browseKey" class="btn-outline btn-sm whitespace-nowrap">
                {{ $t('form.browse') }}
              </button>
            </div>
          </div>
          <div>
            <label class="input-label">{{ $t('form.keyPassphrase') }}</label>
            <input v-model="form.keyPassphrase" type="password" class="input-field" :placeholder="$t('form.keyPassphrasePlaceholder')" />
          </div>
        </template>

        <!-- Group -->
        <div>
          <label class="input-label">{{ $t('form.group') }}</label>
          <input v-model="form.group" type="text" class="input-field" :placeholder="$t('form.groupPlaceholder')" list="groups-list" />
          <datalist id="groups-list">
            <option v-for="g in groups" :key="g" :value="g" />
          </datalist>
        </div>

        <!-- Tags -->
        <div>
          <label class="input-label">{{ $t('form.tags') }}</label>
          <input v-model="tagsInput" type="text" class="input-field" :placeholder="$t('form.tagsPlaceholder')" />
        </div>

        <!-- Advanced toggle -->
        <button type="button" @click="showAdvanced = !showAdvanced" class="flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground transition-colors">
          <svg class="w-3.5 h-3.5 transition-transform" :class="{ 'rotate-90': showAdvanced }" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round" d="M8.25 4.5l7.5 7.5-7.5 7.5" />
          </svg>
          Advanced Options
        </button>

        <template v-if="showAdvanced">
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="input-label">{{ $t('form.keepAlive') }}</label>
              <input v-model.number="form.keepAliveInterval" type="number" class="input-field" placeholder="60" />
            </div>
            <div>
              <label class="input-label">{{ $t('form.timeout') }}</label>
              <input v-model.number="form.connectionTimeout" type="number" class="input-field" placeholder="30" />
            </div>
          </div>

          <div>
            <label class="input-label">{{ $t('form.notes') }}</label>
            <textarea v-model="form.notes" class="input-field h-20 resize-none" :placeholder="$t('form.notesPlaceholder')" />
          </div>
        </template>

        <!-- Actions -->
        <div class="flex items-center justify-between pt-4 border-t">
          <button type="button" @click="testConnection" class="btn-ghost btn-sm gap-1.5" :disabled="testing">
            <svg v-if="testing" class="w-3.5 h-3.5 animate-spin" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
            {{ $t('connections.test') }}
          </button>
          <div class="flex gap-2">
            <button type="button" @click="$emit('close')" class="btn-outline btn-sm">
              {{ $t('form.cancel') }}
            </button>
            <button type="submit" class="btn-primary btn-sm" :disabled="saving">
              {{ $t('form.save') }}
            </button>
          </div>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useConnectionStore } from '../stores/connections'
import { useNotifications } from '../composables/useNotifications'
import { SelectFile, TestSSHConnection } from '../../wailsjs/go/main/App'

const props = defineProps({
  connection: { type: Object, default: null },
})

const emit = defineEmits(['close', 'saved'])

const { t } = useI18n()
const connectionStore = useConnectionStore()
const notifications = useNotifications()

const isEdit = computed(() => !!props.connection?.id)
const showPassword = ref(false)
const showAdvanced = ref(false)
const testing = ref(false)
const saving = ref(false)
const tagsInput = ref('')

const form = reactive({
  id: '',
  name: '',
  host: '',
  port: 22,
  username: '',
  authType: 'password',
  password: '',
  keyPath: '',
  keyPassphrase: '',
  group: '',
  tags: [],
  notes: '',
  keepAliveInterval: 60,
  connectionTimeout: 30,
})

const groups = computed(() => connectionStore.groups)

onMounted(() => {
  if (props.connection) {
    Object.assign(form, {
      ...props.connection,
      password: props.connection.password === '••••••••' ? '' : props.connection.password,
      keyPassphrase: props.connection.keyPassphrase === '••••••••' ? '' : props.connection.keyPassphrase,
    })
    tagsInput.value = (props.connection.tags || []).join(', ')
  }
})

async function browseKey() {
  try {
    const path = await SelectFile()
    if (path) form.keyPath = path
  } catch (e) {
    // Cancelled
  }
}

async function testConnection() {
  testing.value = true
  try {
    await TestSSHConnection(form.host, form.port || 22, form.username, form.authType, form.password, form.keyPath, form.keyPassphrase)
    notifications.success(t('connections.connectionSuccess'))
  } catch (e) {
    notifications.error(t('connections.connectionFailed') + ': ' + e)
  } finally {
    testing.value = false
  }
}

async function handleSubmit() {
  saving.value = true
  try {
    const data = {
      ...form,
      port: form.port || 22,
      tags: tagsInput.value ? tagsInput.value.split(',').map(t => t.trim()).filter(Boolean) : [],
    }

    if (isEdit.value) {
      await connectionStore.updateConnection(data)
    } else {
      await connectionStore.addConnection(data)
    }

    notifications.success(t('connections.saved'))
    emit('saved')
    emit('close')
  } catch (e) {
    notifications.error(String(e))
  } finally {
    saving.value = false
  }
}
</script>
