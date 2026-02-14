import { defineStore } from 'pinia'
import { ref, watch } from 'vue'
import { GetSettings, SaveSettings } from '../../wailsjs/go/main/App'
import { useI18n } from 'vue-i18n'

export const useSettingsStore = defineStore('settings', () => {
    const settings = ref({
        language: 'en',
        theme: 'dark',
        fontSize: 14,
        fontFamily: 'JetBrains Mono, Consolas, monospace',
        defaultPort: 22,
        defaultTimeout: 30,
        keepAlive: 60,
        sessionLogging: false,
        logDirectory: '',
        confirmOnDelete: true,
    })

    const loading = ref(false)

    async function fetchSettings() {
        loading.value = true
        try {
            const result = await GetSettings()
            settings.value = { ...settings.value, ...result }
            applyTheme(settings.value.theme)
            applyLanguage(settings.value.language)
        } catch (e) {
            console.error('Failed to load settings:', e)
        } finally {
            loading.value = false
        }
    }

    async function saveSettings() {
        try {
            await SaveSettings(settings.value)
            applyTheme(settings.value.theme)
            applyLanguage(settings.value.language)
        } catch (e) {
            console.error('Failed to save settings:', e)
            throw e
        }
    }

    function applyTheme(theme) {
        const root = document.documentElement
        if (theme === 'light') {
            root.classList.remove('dark')
            root.classList.add('light')
        } else if (theme === 'dark') {
            root.classList.remove('light')
            root.classList.add('dark')
        } else {
            // System preference
            if (window.matchMedia('(prefers-color-scheme: dark)').matches) {
                root.classList.remove('light')
                root.classList.add('dark')
            } else {
                root.classList.remove('dark')
                root.classList.add('light')
            }
        }
    }

    function applyLanguage(lang) {
        localStorage.setItem('simplessh-language', lang)
    }

    return {
        settings,
        loading,
        fetchSettings,
        saveSettings,
        applyTheme,
    }
})
