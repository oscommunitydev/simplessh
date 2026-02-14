import { createRouter, createWebHashHistory } from 'vue-router'

const routes = [
    {
        path: '/',
        name: 'connections',
        component: () => import('../views/ConnectionsView.vue'),
    },
    {
        path: '/terminal',
        name: 'terminal',
        component: () => import('../views/TerminalView.vue'),
    },
    {
        path: '/sftp',
        name: 'sftp',
        component: () => import('../views/SFTPView.vue'),
    },
    {
        path: '/settings',
        name: 'settings',
        component: () => import('../views/SettingsView.vue'),
    },
    {
        path: '/about',
        name: 'about',
        component: () => import('../views/AboutView.vue'),
    },
]

const router = createRouter({
    history: createWebHashHistory(),
    routes,
})

export default router
