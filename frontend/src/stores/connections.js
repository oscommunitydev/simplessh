import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { GetConnections, AddConnection, UpdateConnection, DeleteConnection, DuplicateConnection, GetGroups } from '../../wailsjs/go/main/App'

export const useConnectionStore = defineStore('connections', () => {
    const connections = ref([])
    const groups = ref([])
    const loading = ref(false)
    const error = ref(null)
    const searchQuery = ref('')
    const selectedGroup = ref('all')

    const filteredConnections = computed(() => {
        let result = connections.value

        // Filter by group
        if (selectedGroup.value !== 'all') {
            if (selectedGroup.value === 'ungrouped') {
                result = result.filter(c => !c.group)
            } else {
                result = result.filter(c => c.group === selectedGroup.value)
            }
        }

        // Filter by search
        if (searchQuery.value) {
            const query = searchQuery.value.toLowerCase()
            result = result.filter(c =>
                c.name?.toLowerCase().includes(query) ||
                c.host?.toLowerCase().includes(query) ||
                c.username?.toLowerCase().includes(query) ||
                c.group?.toLowerCase().includes(query) ||
                c.tags?.some(t => t.toLowerCase().includes(query))
            )
        }

        return result
    })

    async function fetchConnections() {
        loading.value = true
        error.value = null
        try {
            connections.value = await GetConnections()
            groups.value = await GetGroups()
        } catch (e) {
            error.value = e
            connections.value = []
        } finally {
            loading.value = false
        }
    }

    async function addConnection(conn) {
        const result = await AddConnection(conn)
        await fetchConnections()
        return result
    }

    async function updateConnection(conn) {
        await UpdateConnection(conn)
        await fetchConnections()
    }

    async function deleteConnection(id) {
        await DeleteConnection(id)
        await fetchConnections()
    }

    async function duplicateConnection(id) {
        const result = await DuplicateConnection(id)
        await fetchConnections()
        return result
    }

    return {
        connections,
        groups,
        loading,
        error,
        searchQuery,
        selectedGroup,
        filteredConnections,
        fetchConnections,
        addConnection,
        updateConnection,
        deleteConnection,
        duplicateConnection,
    }
})
