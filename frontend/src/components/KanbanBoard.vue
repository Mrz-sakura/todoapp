<template>
  <div class="kanban-board">
    <div
      v-for="column in columns"
      :key="column.id"
      class="kanban-column"
      :class="column.id"
    >
      <div class="column-header">
        <div class="column-title">
          <span class="column-icon">{{ column.icon }}</span>
          <h2>{{ column.title }}</h2>
          <a-badge :count="getColumnTasks(column.id).length" :number-style="{ backgroundColor: 'rgba(255,255,255,0.15)' }" />
        </div>
      </div>

      <draggable
        :list="getColumnTasks(column.id)"
        group="tasks"
        item-key="id"
        class="task-list"
        :class="{ 'empty': getColumnTasks(column.id).length === 0 }"
        ghost-class="ghost-card"
        drag-class="drag-card"
        @change="(evt) => handleDragChange(evt, column.id)"
      >
        <template #item="{ element }">
          <TaskCard
            :task="element"
            @edit="$emit('edit-task', element)"
            @delete="$emit('delete-task', element)"
          />
        </template>
      </draggable>

      <div v-if="getColumnTasks(column.id).length === 0" class="empty-state">
        <span class="empty-icon">{{ column.emptyIcon }}</span>
        <p>No tasks here</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import draggable from 'vuedraggable'
import TaskCard from './TaskCard.vue'
import { moveTask } from '../api/tasks'
import { message } from 'ant-design-vue'

const props = defineProps({
  tasks: {
    type: Object,
    required: true
  }
})

const emit = defineEmits(['task-moved', 'edit-task', 'delete-task'])

const columns = [
  { id: 'todo', title: 'To Do', icon: '📋', emptyIcon: '📝' },
  { id: 'doing', title: 'In Progress', icon: '🚀', emptyIcon: '⏳' },
  { id: 'done', title: 'Done', icon: '✅', emptyIcon: '🎉' }
]

const getColumnTasks = (columnId) => {
  return props.tasks[columnId] || []
}

const handleDragChange = async (evt, columnId) => {
  if (evt.added) {
    const task = evt.added.element
    const newIndex = evt.added.newIndex

    try {
      await moveTask(task.id, { status: columnId, order: newIndex })
      emit('task-moved')
    } catch (error) {
      message.error('Failed to move task')
    }
  }
}
</script>

<style scoped>
.kanban-board {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 1.5rem;
  min-height: calc(100vh - 200px);
}

.kanban-column {
  background: rgba(255, 255, 255, 0.03);
  border-radius: 20px;
  padding: 1.25rem;
  border: 1px solid rgba(255, 255, 255, 0.08);
  display: flex;
  flex-direction: column;
  min-height: 500px;
  transition: all 0.3s ease;
}

.kanban-column:hover {
  border-color: rgba(255, 255, 255, 0.15);
  background: rgba(255, 255, 255, 0.05);
}

.kanban-column.todo .column-header {
  border-bottom: 3px solid #f59e0b;
}

.kanban-column.doing .column-header {
  border-bottom: 3px solid #3b82f6;
}

.kanban-column.done .column-header {
  border-bottom: 3px solid #10b981;
}

.column-header {
  padding-bottom: 1rem;
  margin-bottom: 1rem;
}

.column-title {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.column-icon {
  font-size: 1.25rem;
}

.column-title h2 {
  font-size: 1.1rem;
  font-weight: 600;
  color: #fff;
  margin: 0;
  flex: 1;
}

.task-list {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  min-height: 100px;
  padding: 0.5rem;
  border-radius: 12px;
  transition: background 0.2s ease;
}

.task-list:not(.empty):hover {
  background: rgba(255, 255, 255, 0.02);
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 3rem 1rem;
  color: rgba(255, 255, 255, 0.3);
  text-align: center;
}

.empty-icon {
  font-size: 2.5rem;
  margin-bottom: 0.75rem;
  opacity: 0.5;
}

.empty-state p {
  margin: 0;
  font-size: 0.875rem;
}

.ghost-card {
  opacity: 0.5;
  background: rgba(139, 92, 246, 0.2) !important;
  border: 2px dashed #8b5cf6 !important;
}

.drag-card {
  transform: rotate(3deg);
  cursor: grabbing;
}

@media (max-width: 1024px) {
  .kanban-board {
    grid-template-columns: 1fr;
    gap: 1.5rem;
  }

  .kanban-column {
    min-height: auto;
  }
}
</style>
