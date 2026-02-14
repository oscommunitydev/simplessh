import { defineStore } from 'pinia'
import { ref } from 'vue'
import { ConnectSSH, WriteSSH, ResizeSSH, DisconnectSSH, IsSSHConnected } from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'

export const useTerminalStore = defineStore('terminal', () => {
    const sessions = ref([])
    const activeSessionId = ref(null)

    function addSession(sessionId, serverId, serverName) {
        sessions.value.push({
            id: sessionId,
            serverId,
            serverName,
            status: 'connected',
            message: '',
        })
        activeSessionId.value = sessionId
    }

    function removeSession(sessionId) {
        sessions.value = sessions.value.filter(s => s.id !== sessionId)
        if (activeSessionId.value === sessionId) {
            activeSessionId.value = sessions.value.length > 0
                ? sessions.value[sessions.value.length - 1].id
                : null
        }
    }

    function updateSessionStatus(sessionId, status, message = '') {
        const session = sessions.value.find(s => s.id === sessionId)
        if (session) {
            session.status = status
            session.message = message
        }
    }

    function setActiveSession(sessionId) {
        activeSessionId.value = sessionId
    }

    async function connect(serverId, serverName) {
        try {
            const sessionId = await ConnectSSH(serverId)
            addSession(sessionId, serverId, serverName)
            return sessionId
        } catch (e) {
            throw e
        }
    }

    async function disconnect(sessionId) {
        try {
            await DisconnectSSH(sessionId)
            removeSession(sessionId)
        } catch (e) {
            removeSession(sessionId)
        }
    }

    async function write(sessionId, data) {
        return WriteSSH(sessionId, data)
    }

    async function resize(sessionId, cols, rows) {
        return ResizeSSH(sessionId, cols, rows)
    }

    function initEventListeners() {
        EventsOn('ssh:status', (data) => {
            updateSessionStatus(data.sessionId, data.status, data.message)
            if (data.status === 'disconnected') {
                // Keep the tab but mark as disconnected
            }
        })
    }

    return {
        sessions,
        activeSessionId,
        addSession,
        removeSession,
        updateSessionStatus,
        setActiveSession,
        connect,
        disconnect,
        write,
        resize,
        initEventListeners,
    }
})
