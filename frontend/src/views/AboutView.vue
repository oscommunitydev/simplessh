<template>
  <div class="h-full overflow-y-auto">
    <div class="max-w-2xl mx-auto px-6 py-12">
      <!-- Logo & Title -->
      <div class="text-center mb-10">
        <div class="w-14 h-14 mx-auto mb-4 rounded-lg bg-foreground text-background flex items-center justify-center">
          <svg class="w-7 h-7" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
            <path stroke-linecap="round" stroke-linejoin="round" d="M8 9l3 3-3 3m5 0h3M5 20h14a2 2 0 002-2V6a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
          </svg>
        </div>
        <h1 class="text-xl font-bold mb-1">{{ $t('about.title') }}</h1>
        <p class="text-muted-foreground text-xs">{{ $t('app.version') }}: {{ appVersion }}</p>
        <p class="text-muted-foreground text-sm mt-2 max-w-md mx-auto">{{ $t('about.description') }}</p>
      </div>

      <!-- Features -->
      <section class="card p-5 mb-4">
        <h2 class="text-xs font-medium text-muted-foreground uppercase tracking-wider mb-4">{{ $t('about.features') }}</h2>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
          <div
            v-for="(feature, i) in $tm('about.featureList')"
            :key="i"
            class="flex items-center gap-2.5 p-2.5 rounded-md bg-muted/50"
          >
            <div class="w-6 h-6 rounded-sm bg-foreground/10 flex items-center justify-center flex-shrink-0">
              <svg class="w-3.5 h-3.5 text-foreground" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M4.5 12.75l6 6 9-13.5" />
              </svg>
            </div>
            <span class="text-sm">{{ feature }}</span>
          </div>
        </div>
      </section>

      <!-- Security -->
      <section class="card p-5 mb-4">
        <h2 class="text-xs font-medium text-muted-foreground uppercase tracking-wider mb-3">{{ $t('about.security') }}</h2>
        <p class="text-sm text-muted-foreground leading-relaxed mb-4">{{ $t('about.securityDesc') }}</p>
        
        <div class="space-y-2">
          <div v-for="item in securityItems" :key="item" class="flex items-center gap-2 text-sm">
            <svg class="w-3.5 h-3.5 text-success flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75m-3-7.036A11.959 11.959 0 013.598 6 11.99 11.99 0 003 9.749c0 5.592 3.824 10.29 9 11.623 5.176-1.332 9-6.03 9-11.622 0-1.31-.21-2.571-.598-3.751h-.152c-3.196 0-6.1-1.248-8.25-3.285z" />
            </svg>
            <span class="text-muted-foreground">{{ item }}</span>
          </div>
        </div>
      </section>

      <!-- Tech Stack -->
      <section class="card p-5 mb-4">
        <h2 class="text-xs font-medium text-muted-foreground uppercase tracking-wider mb-4">Tech Stack</h2>
        <div class="flex flex-wrap gap-2">
          <div v-for="tech in techStack" :key="tech.name" class="badge badge-secondary gap-1.5">
            <span>{{ tech.icon }}</span>
            <span>{{ tech.name }}</span>
          </div>
        </div>
      </section>

      <!-- Footer -->
      <div class="text-center text-muted-foreground text-xs mt-6 space-y-1">
        <p>{{ $t('about.license') }}</p>
        <p>Built with Wails + Vue 3 + Go</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { GetAppVersion } from '../../wailsjs/go/main/App'

const appVersion = ref('1.0.0')

const securityItems = [
  'AES-256-GCM Encryption',
  'PBKDF2 Key Derivation (100,000 iterations)',
  'Unique Random Salt Per Encryption',
  'No Plaintext Password Storage',
  'File Permissions 0600 (Owner-Only)',
]

const techStack = [
  { name: 'Wails v2', icon: '🏗️' },
  { name: 'Go', icon: '🐹' },
  { name: 'Vue 3', icon: '💚' },
  { name: 'Vite', icon: '⚡' },
  { name: 'TailwindCSS', icon: '🎨' },
  { name: 'xterm.js', icon: '💻' },
  { name: 'AES-256', icon: '🔐' },
  { name: 'SFTP', icon: '📁' },
  { name: 'i18n', icon: '🌍' },
]

onMounted(async () => {
  try {
    appVersion.value = await GetAppVersion()
  } catch (e) {
    // Fallback
  }
})
</script>
