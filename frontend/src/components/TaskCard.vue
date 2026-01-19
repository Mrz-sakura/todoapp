<template>
  <div class="task-card" @mouseenter="showActions = true" @mouseleave="showActions = false">
    <div class="task-content">
      <h3 class="task-title">{{ task.title }}</h3>
      <p v-if="task.description" class="task-description">{{ task.description }}</p>
    </div>

    <div class="task-footer">
      <span class="task-date">
        <ClockCircleOutlined />
        {{ formatDate(task.createdAt) }}
      </span>

      <transition name="fade">
        <div v-show="showActions" class="task-actions">
          <a-button
            type="primary"
            size="small"
            shape="circle"
            @click.stop="$emit('edit', task)"
            class="action-btn edit-btn"
          >
            <template #icon><EditOutlined /></template>
          </a-button>
          <a-button
            danger
            size="small"
            shape="circle"
            @click.stop="$emit('delete', task)"
            class="action-btn delete-btn"
          >
            <template #icon><DeleteOutlined /></template>
          </a-button>
        </div>
      </transition>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { EditOutlined, DeleteOutlined, ClockCircleOutlined } from '@ant-design/icons-vue'

defineProps({
  task: {
    type: Object,
    required: true
  }
})

defineEmits(['edit', 'delete'])

const showActions = ref(false)

const formatDate = (dateString) => {
  if (!dateString) return ''
  const date = new Date(dateString)
  return date.toLocaleDateString('en-US', {
    month: 'short',
    day: 'numeric'
  })
}
</script>

<style scoped>
.task-card {
  background: rgba(255, 255, 255, 0.08);
  border-radius: 14px;
  padding: 1rem;
  cursor: grab;
  transition: all 0.3s ease;
  border: 1px solid rgba(255, 255, 255, 0.08);
  position: relative;
}

.task-card:hover {
  background: rgba(255, 255, 255, 0.12);
  transform: translateY(-2px);
  box-shadow: 0 8px 30px rgba(0, 0, 0, 0.3);
  border-color: rgba(139, 92, 246, 0.3);
}

.task-card:active {
  cursor: grabbing;
}

.task-content {
  margin-bottom: 0.75rem;
}

.task-title {
  font-size: 0.95rem;
  font-weight: 600;
  color: #fff;
  margin: 0 0 0.5rem;
  line-height: 1.4;
}

.task-description {
  font-size: 0.8rem;
  color: rgba(255, 255, 255, 0.6);
  margin: 0;
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.task-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 0.5rem;
}

.task-date {
  display: flex;
  align-items: center;
  gap: 0.35rem;
  font-size: 0.7rem;
  color: rgba(255, 255, 255, 0.4);
}

.task-actions {
  display: flex;
  gap: 0.5rem;
}

.action-btn {
  width: 28px !important;
  height: 28px !important;
  min-width: 28px !important;
  border: none !important;
  display: flex !important;
  align-items: center !important;
  justify-content: center !important;
}

.edit-btn {
  background: rgba(59, 130, 246, 0.8) !important;
}

.edit-btn:hover {
  background: rgba(59, 130, 246, 1) !important;
}

.delete-btn {
  background: rgba(239, 68, 68, 0.8) !important;
}

.delete-btn:hover {
  background: rgba(239, 68, 68, 1) !important;
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
