import axios from 'axios'

const API_BASE = '/api'

const api = axios.create({
    baseURL: API_BASE,
    headers: {
        'Content-Type': 'application/json'
    }
})

export const getTasks = async () => {
    const response = await api.get('/tasks')
    return response.data
}

export const createTask = async (taskData) => {
    const response = await api.post('/tasks', taskData)
    return response.data
}

export const updateTask = async (id, taskData) => {
    const response = await api.put(`/tasks/${id}`, taskData)
    return response.data
}

export const deleteTask = async (id) => {
    const response = await api.delete(`/tasks/${id}`)
    return response.data
}

export const moveTask = async (id, moveData) => {
    const response = await api.put(`/tasks/${id}/move`, moveData)
    return response.data
}

export const reorderTasks = async (tasks) => {
    const response = await api.put('/tasks/reorder', { tasks })
    return response.data
}
