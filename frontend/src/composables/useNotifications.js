import { ref } from 'vue'

const notifications = ref([])
let nextId = 0

export function useNotifications() {
    function addNotification(message, type = 'info', duration = 4000) {
        const id = nextId++
        notifications.value.push({ id, message, type, visible: true })

        if (duration > 0) {
            setTimeout(() => {
                removeNotification(id)
            }, duration)
        }

        return id
    }

    function removeNotification(id) {
        const index = notifications.value.findIndex(n => n.id === id)
        if (index !== -1) {
            notifications.value[index].visible = false
            setTimeout(() => {
                notifications.value = notifications.value.filter(n => n.id !== id)
            }, 300)
        }
    }

    function success(message, duration) {
        return addNotification(message, 'success', duration)
    }

    function error(message, duration) {
        return addNotification(message, 'error', duration)
    }

    function warning(message, duration) {
        return addNotification(message, 'warning', duration)
    }

    function info(message, duration) {
        return addNotification(message, 'info', duration)
    }

    return {
        notifications,
        addNotification,
        removeNotification,
        success,
        error,
        warning,
        info,
    }
}
