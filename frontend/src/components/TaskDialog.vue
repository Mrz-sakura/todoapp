<template>
  <a-modal
    :open="open"
    :title="mode === 'add' ? 'Create New Task' : 'Edit Task'"
    :width="500"
    @cancel="handleCancel"
    @ok="handleSubmit"
    :ok-text="mode === 'add' ? 'Create Task' : 'Save Changes'"
    :confirm-loading="loading"
    class="task-dialog"
    :mask-closable="false"
  >
    <a-form
      :model="form"
      :rules="rules"
      ref="formRef"
      layout="vertical"
      class="task-form"
    >
      <a-form-item label="Title" name="title">
        <a-input
          v-model:value="form.title"
          placeholder="Enter task title"
          size="large"
        />
      </a-form-item>

      <a-form-item label="Description" name="description">
        <a-textarea
          v-model:value="form.description"
          :rows="4"
          placeholder="Enter task description (optional)"
        />
      </a-form-item>

      <a-form-item v-if="mode === 'add'" label="Column" name="status">
        <a-select
          v-model:value="form.status"
          placeholder="Select column"
          size="large"
        >
          <a-select-option value="todo">📋 To Do</a-select-option>
          <a-select-option value="doing">🚀 In Progress</a-select-option>
          <a-select-option value="done">✅ Done</a-select-option>
        </a-select>
      </a-form-item>
    </a-form>
  </a-modal>
</template>

<script setup>
import { ref, watch, reactive } from 'vue'

const props = defineProps({
  open: Boolean,
  task: Object,
  mode: {
    type: String,
    default: 'add'
  }
})

const emit = defineEmits(['update:open', 'save'])

const formRef = ref(null)
const loading = ref(false)

const form = reactive({
  title: '',
  description: '',
  status: 'todo'
})

const rules = {
  title: [
    { required: true, message: 'Please enter a title', trigger: 'blur' },
    { min: 1, max: 200, message: 'Title must be between 1 and 200 characters', trigger: 'blur' }
  ]
}

watch(() => props.open, (newVal) => {
  if (newVal) {
    if (props.mode === 'edit' && props.task) {
      form.title = props.task.title || ''
      form.description = props.task.description || ''
      form.status = props.task.status || 'todo'
    } else {
      form.title = ''
      form.description = ''
      form.status = 'todo'
    }
  }
})

const handleCancel = () => {
  emit('update:open', false)
}

const handleSubmit = async () => {
  try {
    await formRef.value.validate()
    loading.value = true
    emit('save', {
      title: form.title,
      description: form.description,
      status: form.status
    })
  } catch (error) {
    // Validation failed
  } finally {
    loading.value = false
  }
}
</script>

<style>
.task-dialog .ant-modal-content {
  border-radius: 20px;
  background: linear-gradient(135deg, #1e1e2e 0%, #2a2a40 100%);
  border: 1px solid rgba(255, 255, 255, 0.1);
}

.task-dialog .ant-modal-header {
  background: transparent;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
  padding: 1.5rem;
}

.task-dialog .ant-modal-title {
  color: #fff;
  font-weight: 600;
}

.task-dialog .ant-modal-body {
  padding: 1.5rem;
}

.task-dialog .ant-modal-close {
  color: rgba(255, 255, 255, 0.6);
}

.task-dialog .ant-modal-close:hover {
  color: #fff;
}

.task-dialog .ant-modal-footer {
  border-top: 1px solid rgba(255, 255, 255, 0.1);
  padding: 1rem 1.5rem 1.5rem;
}

.task-form .ant-form-item-label > label {
  color: rgba(255, 255, 255, 0.8);
  font-weight: 500;
}

.task-form .ant-input,
.task-form .ant-input-textarea textarea,
.task-form .ant-select-selector {
  background: rgba(255, 255, 255, 0.05) !important;
  border-color: rgba(255, 255, 255, 0.1) !important;
  color: #fff !important;
}

.task-form .ant-input::placeholder,
.task-form .ant-input-textarea textarea::placeholder {
  color: rgba(255, 255, 255, 0.4) !important;
}

.task-form .ant-select-selection-placeholder {
  color: rgba(255, 255, 255, 0.4) !important;
}

.task-form .ant-select-selection-item {
  color: #fff !important;
}

.task-form .ant-select-arrow {
  color: rgba(255, 255, 255, 0.4);
}
</style>
