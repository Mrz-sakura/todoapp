<template>
  <div class="app-container">
    <header class="app-header">
      <div class="header-content">
        <div class="logo">
          <svg class="logo-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
            <rect x="3" y="3" width="7" height="7" rx="1.5" fill="currentColor" opacity="0.9"/>
            <rect x="14" y="3" width="7" height="7" rx="1.5" fill="currentColor" opacity="0.7"/>
            <rect x="3" y="14" width="7" height="7" rx="1.5" fill="currentColor" opacity="0.5"/>
            <rect x="14" y="14" width="7" height="7" rx="1.5" fill="currentColor" opacity="0.3"/>
          </svg>
          <h1>Kanban Board</h1>
        </div>
        <a-button type="primary" @click="showAddDialog" class="add-task-btn">
          <template #icon><PlusOutlined /></template>
          Add Task
        </a-button>
      </div>
    </header>

    <main class="kanban-container">
      <KanbanBoard
        :tasks="tasks"
        @task-moved="handleTaskMoved"
        @edit-task="handleEditTask"
        @delete-task="handleDeleteTask"
      />
    </main>

    <TaskDialog
      :open="dialogVisible"
      :task="currentTask"
      :mode="dialogMode"
      @update:open="dialogVisible = $event"
      @save="handleSaveTask"
    />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { message, Modal } from 'ant-design-vue'
import { PlusOutlined } from '@ant-design/icons-vue'
import KanbanBoard from './components/KanbanBoard.vue'
import TaskDialog from './components/TaskDialog.vue'
import { getTasks, createTask, updateTask, deleteTask } from './api/tasks'

const tasks = ref({
  todo: [],
  doing: [],
  done: []
})

const dialogVisible = ref(false)
const dialogMode = ref('add')
const currentTask = ref(null)

const fetchTasks = async () => {
  try {
    const data = await getTasks()
    tasks.value = data
  } catch (error) {
    message.error('Failed to fetch tasks')
  }
}

const showAddDialog = () => {
  dialogMode.value = 'add'
  currentTask.value = null
  dialogVisible.value = true
}

const handleEditTask = (task) => {
  dialogMode.value = 'edit'
  currentTask.value = { ...task }
  dialogVisible.value = true
}

const handleSaveTask = async (taskData) => {
  try {
    if (dialogMode.value === 'add') {
      await createTask(taskData)
      message.success('Task created successfully')
    } else {
      await updateTask(currentTask.value.id, taskData)
      message.success('Task updated successfully')
    }
    dialogVisible.value = false
    await fetchTasks()
  } catch (error) {
    message.error('Failed to save task')
  }
}

const handleDeleteTask = async (task) => {
  Modal.confirm({
    title: 'Delete Task',
    content: 'Are you sure you want to delete this task?',
    okText: 'Delete',
    okType: 'danger',
    cancelText: 'Cancel',
    async onOk() {
      try {
        await deleteTask(task.id)
        message.success('Task deleted successfully')
        await fetchTasks()
      } catch (error) {
        message.error('Failed to delete task')
      }
    }
  })
}

const handleTaskMoved = async () => {
  // Tasks are already updated locally by the drag-and-drop
  // The KanbanBoard component handles the API call
}

onMounted(() => {
  fetchTasks()
})
</script>

<style scoped>
.app-container {
  min-height: 100vh;
  background: linear-gradient(135deg, #1a1c2e 0%, #2d1f3d 50%, #1a2a3a 100%);
}

.app-header {
  background: rgba(255, 255, 255, 0.05);
  backdrop-filter: blur(10px);
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
  padding: 1rem 2rem;
  position: sticky;
  top: 0;
  z-index: 100;
}

.header-content {
  max-width: 1400px;
  margin: 0 auto;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.logo {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.logo-icon {
  width: 36px;
  height: 36px;
  color: #a78bfa;
}

.logo h1 {
  font-size: 1.5rem;
  font-weight: 600;
  color: #fff;
  margin: 0;
  background: linear-gradient(90deg, #a78bfa 0%, #60a5fa 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.add-task-btn {
  background: linear-gradient(135deg, #8b5cf6 0%, #6366f1 100%) !important;
  border: none !important;
  font-weight: 500;
  padding: 0 1.5rem;
  height: 40px;
  border-radius: 12px !important;
  transition: all 0.3s ease;
}

.add-task-btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(139, 92, 246, 0.4);
}

.kanban-container {
  max-width: 1400px;
  margin: 0 auto;
  padding: 2rem;
}
</style>
