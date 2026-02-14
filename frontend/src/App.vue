<template>
  <div class="h-full flex" :class="themeClass">
    <!-- Sidebar -->
    <aside class="w-14 flex flex-col items-center py-3 bg-sidebar border-r border-sidebar-border">
      <!-- Logo -->
      <div class="mb-4">
        <div class="w-8 h-8 rounded-md bg-foreground text-background flex items-center justify-center">
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round" d="M8 9l3 3-3 3m5 0h3M5 20h14a2 2 0 002-2V6a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
          </svg>
        </div>
      </div>

      <!-- Navigation -->
      <nav class="flex flex-col items-center gap-1 flex-1">
        <button
          v-for="item in navItems"
          :key="item.route"
          @click="navigate(item.route)"
          class="nav-btn group relative"
          :class="{ 'active': currentRoute === item.route }"
        >
          <component :is="item.icon" class="w-4 h-4" />
          <!-- Tooltip -->
          <span class="absolute left-full ml-2 px-2 py-1 bg-popover text-popover-foreground text-xs rounded-md border whitespace-nowrap opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-50 shadow-md">
            {{ item.label }}
          </span>
          <!-- Session badge -->
          <span
            v-if="item.route === 'terminal' && sessionCount > 0"
            class="absolute -top-1 -right-1 w-4 h-4 bg-foreground text-background text-[10px] flex items-center justify-center rounded-full font-semibold"
          >
            {{ sessionCount }}
          </span>
        </button>
      </nav>

      <!-- Settings & About -->
      <div class="flex flex-col items-center gap-1">
        <button
          @click="navigate('settings')"
          class="nav-btn group relative"
          :class="{ 'active': currentRoute === 'settings' }"
        >
          <SettingsIcon class="w-4 h-4" />
          <span class="absolute left-full ml-2 px-2 py-1 bg-popover text-popover-foreground text-xs rounded-md border whitespace-nowrap opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-50 shadow-md">
            {{ $t('nav.settings') }}
          </span>
        </button>
        <button
          @click="navigate('about')"
          class="nav-btn group relative"
          :class="{ 'active': currentRoute === 'about' }"
        >
          <InfoIcon class="w-4 h-4" />
          <span class="absolute left-full ml-2 px-2 py-1 bg-popover text-popover-foreground text-xs rounded-md border whitespace-nowrap opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-50 shadow-md">
            {{ $t('nav.about') }}
          </span>
        </button>
      </div>
    </aside>

    <!-- Main Content -->
    <main class="flex-1 overflow-hidden bg-background">
      <router-view v-slot="{ Component }">
        <transition name="fade" mode="out-in">
          <component :is="Component" />
        </transition>
      </router-view>
    </main>

    <!-- Notifications -->
    <NotificationToast />
  </div>
</template>

<script setup>
import { computed, onMounted, h } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useSettingsStore } from './stores/settings'
import { useTerminalStore } from './stores/terminal'
import { useConnectionStore } from './stores/connections'
import NotificationToast from './components/NotificationToast.vue'

const router = useRouter()
const route = useRoute()
const { t } = useI18n()
const settingsStore = useSettingsStore()
const terminalStore = useTerminalStore()
const connectionStore = useConnectionStore()

const currentRoute = computed(() => route.name)
const sessionCount = computed(() => terminalStore.sessions.length)
const themeClass = computed(() => settingsStore.settings.theme === 'light' ? 'light' : 'dark')

// Icons as inline components
const ServerIcon = {
  render: () => h('svg', { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' }, [
    h('path', { 'stroke-linecap': 'round', 'stroke-linejoin': 'round', d: 'M5.25 14.25h13.5m-13.5 0a3 3 0 01-3-3m3 3a3 3 0 100 6h13.5a3 3 0 100-6m-16.5-3a3 3 0 013-3h13.5a3 3 0 013 3m-19.5 0a4.5 4.5 0 01.9-2.7L5.737 5.1a3.375 3.375 0 012.7-1.35h7.126c1.062 0 2.062.5 2.7 1.35l2.587 3.45a4.5 4.5 0 01.9 2.7m0 0a3 3 0 01-3 3m0 3h.008v.008h-.008v-.008zm0-6h.008v.008h-.008v-.008zm-3 6h.008v.008h-.008v-.008zm0-6h.008v.008h-.008v-.008z' })
  ])
}

const TerminalIcon = {
  render: () => h('svg', { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' }, [
    h('path', { 'stroke-linecap': 'round', 'stroke-linejoin': 'round', d: 'm6.75 7.5 3 2.25-3 2.25m4.5 0h3m-9 8.25h13.5A2.25 2.25 0 0 0 21 18V6a2.25 2.25 0 0 0-2.25-2.25H5.25A2.25 2.25 0 0 0 3 6v12a2.25 2.25 0 0 0 2.25 2.25Z' })
  ])
}

const FolderIcon = {
  render: () => h('svg', { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' }, [
    h('path', { 'stroke-linecap': 'round', 'stroke-linejoin': 'round', d: 'M2.25 12.75V12A2.25 2.25 0 014.5 9.75h15A2.25 2.25 0 0121.75 12v.75m-8.69-6.44l-2.12-2.12a1.5 1.5 0 00-1.061-.44H4.5A2.25 2.25 0 002.25 6v12a2.25 2.25 0 002.25 2.25h15A2.25 2.25 0 0021.75 18V9a2.25 2.25 0 00-2.25-2.25h-5.379a1.5 1.5 0 01-1.06-.44z' })
  ])
}

const SettingsIcon = {
  render: () => h('svg', { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' }, [
    h('path', { 'stroke-linecap': 'round', 'stroke-linejoin': 'round', d: 'M9.594 3.94c.09-.542.56-.94 1.11-.94h2.593c.55 0 1.02.398 1.11.94l.213 1.281c.063.374.313.686.645.87.074.04.147.083.22.127.324.196.72.257 1.075.124l1.217-.456a1.125 1.125 0 011.37.49l1.296 2.247a1.125 1.125 0 01-.26 1.431l-1.003.827c-.293.24-.438.613-.431.992a6.759 6.759 0 010 .255c-.007.378.138.75.43.99l1.005.828c.424.35.534.954.26 1.43l-1.298 2.247a1.125 1.125 0 01-1.369.491l-1.217-.456c-.355-.133-.75-.072-1.076.124a6.57 6.57 0 01-.22.128c-.331.183-.581.495-.644.869l-.213 1.28c-.09.543-.56.941-1.11.941h-2.594c-.55 0-1.02-.398-1.11-.94l-.213-1.281c-.062-.374-.312-.686-.644-.87a6.52 6.52 0 01-.22-.127c-.325-.196-.72-.257-1.076-.124l-1.217.456a1.125 1.125 0 01-1.369-.49l-1.297-2.247a1.125 1.125 0 01.26-1.431l1.004-.827c.292-.24.437-.613.43-.992a6.932 6.932 0 010-.255c.007-.378-.138-.75-.43-.99l-1.004-.828a1.125 1.125 0 01-.26-1.43l1.297-2.247a1.125 1.125 0 011.37-.491l1.216.456c.356.133.751.072 1.076-.124.072-.044.146-.087.22-.128.332-.183.582-.495.644-.869l.214-1.281z' }),
    h('path', { 'stroke-linecap': 'round', 'stroke-linejoin': 'round', d: 'M15 12a3 3 0 11-6 0 3 3 0 016 0z' })
  ])
}

const InfoIcon = {
  render: () => h('svg', { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' }, [
    h('path', { 'stroke-linecap': 'round', 'stroke-linejoin': 'round', d: 'm11.25 11.25.041-.02a.75.75 0 0 1 1.063.852l-.708 2.836a.75.75 0 0 0 1.063.853l.041-.021M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Zm-9-3.75h.008v.008H12V8.25Z' })
  ])
}

const navItems = computed(() => [
  { route: 'connections', label: t('nav.connections'), icon: ServerIcon },
  { route: 'terminal', label: t('nav.terminal'), icon: TerminalIcon },
  { route: 'sftp', label: t('nav.sftp'), icon: FolderIcon },
])

function navigate(routeName) {
  router.push({ name: routeName })
}

onMounted(async () => {
  await settingsStore.fetchSettings()
  await connectionStore.fetchConnections()
  terminalStore.initEventListeners()
})
</script>

<style scoped>
.nav-btn {
  @apply w-8 h-8 flex items-center justify-center rounded-md text-sidebar-foreground/60
         hover:text-sidebar-foreground hover:bg-sidebar-accent transition-colors duration-150
         relative cursor-pointer;
}

.nav-btn.active {
  @apply text-sidebar-accent-foreground bg-sidebar-accent;
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.15s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
