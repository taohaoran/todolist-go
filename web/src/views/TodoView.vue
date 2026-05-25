<script setup>
import { ref, computed, onMounted } from 'vue'
import { useTodoStore } from '../stores/todo'
import { useCategoryStore } from '../stores/category'

const todoStore = useTodoStore()
const catStore = useCategoryStore()

// --- modal state ---
const showModal = ref(false)
const editingTodo = ref(null)
const form = ref({ title: '', description: '', priority: 'medium', status: 'pending', due_date: '', category_id: undefined })

// --- category section ---
const showCategories = ref(false)
const catForm = ref({ name: '', color: '#6366f1' })

// status / priority display helpers
const statusLabels = { pending: '待办', in_progress: '进行中', completed: '已完成' }
const statusColors = { pending: '#f59e0b', in_progress: '#3b82f6', completed: '#10b981' }
const priorityLabels = { low: '低', medium: '中', high: '高' }
const priorityColors = { low: '#9ca3af', medium: '#f59e0b', high: '#ef4444' }

const isFiltered = computed(() => {
  const f = todoStore.filter
  return f.status || f.priority || f.category_id || f.search
})

function resetFilters() {
  todoStore.setFilter({ status: '', priority: '', category_id: undefined, search: '' })
  todoStore.load()
}

function openCreate() {
  editingTodo.value = null
  form.value = { title: '', description: '', priority: 'medium', status: 'pending', due_date: '', category_id: undefined }
  showModal.value = true
}

function openEdit(todo) {
  editingTodo.value = todo
  form.value = {
    title: todo.title,
    description: todo.description || '',
    priority: todo.priority,
    status: todo.status,
    due_date: todo.due_date ? todo.due_date.substring(0, 10) : '',
    category_id: todo.category_id,
  }
  showModal.value = true
}

async function saveTodo() {
  const payload = {
    ...form.value,
    due_date: form.value.due_date ? new Date(form.value.due_date).toISOString() : null,
    category_id: form.value.category_id || undefined,
  }
  if (editingTodo.value) {
    await todoStore.update(editingTodo.value.id, payload)
  } else {
    await todoStore.create(payload)
  }
  showModal.value = false
}

async function toggleStatus(todo) {
  const next = todo.status === 'completed' ? 'pending' : 'completed'
  await todoStore.update(todo.id, { status: next })
}

// --- category CRUD ---
async function addCategory() {
  if (!catForm.value.name.trim()) return
  await catStore.create(catForm.value)
  catForm.value = { name: '', color: '#6366f1' }
}

async function removeCategory(id) {
  await catStore.remove(id)
}

function getCatName(id) {
  return catStore.categories.find((c) => c.id === id)?.name || ''
}

function getCatColor(id) {
  return catStore.categories.find((c) => c.id === id)?.color || '#6b7280'
}

// --- pagination ---
function goPage(page) {
  todoStore.setFilter({ page })
  todoStore.load()
}

const totalPages = computed(() => Math.max(1, Math.ceil(todoStore.total / todoStore.filter.page_size)))

onMounted(() => {
  todoStore.load()
  catStore.load()
})
</script>

<template>
  <div class="todo-page">
    <!-- filter bar -->
    <div class="filter-bar">
      <input
        v-model="todoStore.filter.search"
        type="text"
        class="search-input"
        placeholder="搜索标题或描述..."
        @input="todoStore.load()"
      />
      <select v-model="todoStore.filter.status" @change="todoStore.load()" class="select-sm">
        <option value="">全部状态</option>
        <option value="pending">待办</option>
        <option value="in_progress">进行中</option>
        <option value="completed">已完成</option>
      </select>
      <select v-model="todoStore.filter.priority" @change="todoStore.load()" class="select-sm">
        <option value="">全部优先级</option>
        <option value="high">高</option>
        <option value="medium">中</option>
        <option value="low">低</option>
      </select>
      <select v-model="todoStore.filter.category_id" @change="todoStore.load()" class="select-sm">
        <option :value="undefined">全部分类</option>
        <option v-for="c in catStore.categories" :key="c.id" :value="c.id">{{ c.name }}</option>
      </select>
      <button v-if="isFiltered" @click="resetFilters" class="btn-sm btn-ghost">清除筛选</button>
    </div>

    <!-- action row -->
    <div class="action-row">
      <button @click="openCreate" class="btn-primary">+ 新建待办</button>
      <button @click="showCategories = !showCategories" class="btn-sm btn-ghost">
        {{ showCategories ? '收起' : '管理' }}分类 ({{ catStore.categories.length }})
      </button>
    </div>

    <!-- category manager -->
    <div v-if="showCategories" class="category-panel">
      <div class="cat-add-row">
        <input v-model="catForm.name" type="text" placeholder="分类名称" class="input-sm" @keyup.enter="addCategory" />
        <input v-model="catForm.color" type="color" class="color-picker" />
        <button @click="addCategory" class="btn-sm btn-primary">添加</button>
      </div>
      <div class="cat-list">
        <span v-for="c in catStore.categories" :key="c.id" class="cat-chip" :style="{ borderColor: c.color }">
          <span class="cat-dot" :style="{ background: c.color }"></span>
          {{ c.name }}
          <button @click="removeCategory(c.id)" class="cat-del" title="删除分类">&times;</button>
        </span>
        <span v-if="catStore.categories.length === 0" class="text-muted">暂无分类</span>
      </div>
    </div>

    <!-- todo list -->
    <div v-if="todoStore.loading" class="loading">加载中...</div>

    <div v-else-if="todoStore.todos.length === 0" class="empty">
      <p>暂无待办事项</p>
      <p class="text-muted">点击「新建待办」开始</p>
    </div>

    <div v-else class="todo-list">
      <div
        v-for="todo in todoStore.todos"
        :key="todo.id"
        class="todo-item"
        :class="{ completed: todo.status === 'completed' }"
      >
        <div class="todo-left">
          <input
            type="checkbox"
            :checked="todo.status === 'completed'"
            @change="toggleStatus(todo)"
          />
          <div class="todo-content">
            <div class="todo-title-row">
              <span class="todo-title">{{ todo.title }}</span>
              <span class="badge" :style="{ background: statusColors[todo.status] }">
                {{ statusLabels[todo.status] }}
              </span>
              <span class="badge badge-priority" :style="{ background: priorityColors[todo.priority] }">
                {{ priorityLabels[todo.priority] }}
              </span>
            </div>
            <p v-if="todo.description" class="todo-desc">{{ todo.description }}</p>
            <div class="todo-meta">
              <span v-if="todo.category" class="cat-dot-sm" :style="{ background: todo.category.color }"></span>
              <span v-if="todo.category">{{ todo.category.name }}</span>
              <span v-if="todo.due_date" class="due-date">
                {{ new Date(todo.due_date).toLocaleDateString('zh-CN') }}
              </span>
            </div>
          </div>
        </div>
        <div class="todo-right">
          <button @click="openEdit(todo)" class="btn-sm btn-ghost">编辑</button>
          <button @click="todoStore.remove(todo.id)" class="btn-sm btn-danger">删除</button>
        </div>
      </div>
    </div>

    <!-- pagination -->
    <div v-if="totalPages > 1" class="pagination">
      <button :disabled="todoStore.filter.page <= 1" @click="goPage(todoStore.filter.page - 1)" class="btn-sm btn-ghost">上一页</button>
      <span class="page-info">{{ todoStore.filter.page }} / {{ totalPages }} (共 {{ todoStore.total }} 条)</span>
      <button :disabled="todoStore.filter.page >= totalPages" @click="goPage(todoStore.filter.page + 1)" class="btn-sm btn-ghost">下一页</button>
    </div>

    <!-- create / edit modal -->
    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal">
        <h3>{{ editingTodo ? '编辑待办' : '新建待办' }}</h3>
        <label>标题</label>
        <input v-model="form.title" type="text" placeholder="待办标题" required />

        <label>描述</label>
        <textarea v-model="form.description" rows="2" placeholder="可选"></textarea>

        <div class="form-row">
          <div class="form-group">
            <label>状态</label>
            <select v-model="form.status">
              <option value="pending">待办</option>
              <option value="in_progress">进行中</option>
              <option value="completed">已完成</option>
            </select>
          </div>
          <div class="form-group">
            <label>优先级</label>
            <select v-model="form.priority">
              <option value="low">低</option>
              <option value="medium">中</option>
              <option value="high">高</option>
            </select>
          </div>
        </div>

        <label>截止日期</label>
        <input v-model="form.due_date" type="date" />

        <label>分类</label>
        <select v-model="form.category_id">
          <option :value="undefined">无分类</option>
          <option v-for="c in catStore.categories" :key="c.id" :value="c.id">{{ c.name }}</option>
        </select>

        <div class="modal-actions">
          <button @click="showModal = false" class="btn-ghost">取消</button>
          <button @click="saveTodo" class="btn-primary" :disabled="!form.title.trim()">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.todo-page { padding-top: 8px; }

/* filter bar */
.filter-bar {
  display: flex; gap: 8px; flex-wrap: wrap; margin-bottom: 12px;
}
.search-input {
  flex: 1; min-width: 160px; padding: 6px 10px; border: 1px solid #d1d5db;
  border-radius: 6px; font-size: 14px; outline: none;
}
.search-input:focus { border-color: #6366f1; }
.select-sm {
  padding: 6px 10px; border: 1px solid #d1d5db; border-radius: 6px;
  font-size: 13px; background: #fff; outline: none;
}

/* buttons */
.action-row { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.btn-primary {
  padding: 8px 16px; background: #6366f1; color: #fff; border: none;
  border-radius: 6px; font-size: 14px; cursor: pointer;
}
.btn-primary:hover { background: #4f46e5; }
.btn-primary:disabled { opacity: 0.5; cursor: not-allowed; }
.btn-sm { padding: 5px 10px; border-radius: 5px; font-size: 13px; cursor: pointer; border: 1px solid #d1d5db; background: #fff; }
.btn-ghost { border: 1px solid #d1d5db; background: #fff; color: #374151; }
.btn-ghost:hover { background: #f3f4f6; }
.btn-danger { border-color: #fca5a5; color: #dc2626; }
.btn-danger:hover { background: #fef2f2; }

/* category panel */
.category-panel {
  background: #fff; border: 1px solid #e5e7eb; border-radius: 8px; padding: 12px; margin-bottom: 16px;
}
.cat-add-row { display: flex; gap: 8px; margin-bottom: 10px; }
.input-sm {
  padding: 5px 8px; border: 1px solid #d1d5db; border-radius: 5px; font-size: 13px; outline: none;
}
.color-picker { width: 36px; height: 30px; border: 1px solid #d1d5db; border-radius: 4px; cursor: pointer; }
.cat-list { display: flex; gap: 8px; flex-wrap: wrap; }
.cat-chip {
  display: inline-flex; align-items: center; gap: 4px;
  padding: 3px 10px; border: 1.5px solid; border-radius: 16px; font-size: 13px;
}
.cat-dot { width: 8px; height: 8px; border-radius: 50%; }
.cat-dot-sm { width: 8px; height: 8px; border-radius: 50%; display: inline-block; }
.cat-del {
  background: none; border: none; color: #9ca3af; cursor: pointer; font-size: 16px;
  line-height: 1; padding: 0 2px;
}
.cat-del:hover { color: #ef4444; }

/* todo list */
.todo-list { display: flex; flex-direction: column; gap: 8px; }
.todo-item {
  display: flex; justify-content: space-between; align-items: flex-start;
  background: #fff; border: 1px solid #e5e7eb; border-radius: 8px; padding: 14px 16px;
  transition: box-shadow 0.15s;
}
.todo-item:hover { box-shadow: 0 2px 8px rgba(0,0,0,0.06); }
.todo-item.completed { opacity: 0.6; }
.todo-item.completed .todo-title { text-decoration: line-through; }

.todo-left { display: flex; gap: 12px; align-items: flex-start; }
.todo-left input[type="checkbox"] { margin-top: 3px; width: 16px; height: 16px; cursor: pointer; }
.todo-content { min-width: 0; }
.todo-title-row { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; margin-bottom: 4px; }
.todo-title { font-weight: 600; font-size: 15px; }
.todo-desc { color: #6b7280; font-size: 13px; margin-bottom: 6px; line-height: 1.4; }
.todo-meta { display: flex; align-items: center; gap: 8px; font-size: 12px; color: #9ca3af; }
.due-date { color: #f59e0b; }
.todo-right { display: flex; gap: 4px; flex-shrink: 0; margin-left: 12px; }

/* badges */
.badge {
  padding: 1px 8px; border-radius: 10px; font-size: 11px; color: #fff; font-weight: 500;
}
.badge-priority { font-size: 10px; }

/* pagination */
.pagination { display: flex; justify-content: center; align-items: center; gap: 16px; margin-top: 20px; }
.page-info { font-size: 13px; color: #6b7280; }

/* modal */
.modal-overlay {
  position: fixed; inset: 0; background: rgba(0,0,0,0.35);
  display: flex; justify-content: center; align-items: center; z-index: 100;
}
.modal {
  background: #fff; padding: 24px; border-radius: 10px; width: 100%; max-width: 480px;
  display: flex; flex-direction: column; gap: 10px;
}
.modal h3 { font-size: 17px; margin-bottom: 4px; }
.modal label { font-size: 13px; font-weight: 500; color: #374151; }
.modal input, .modal select, .modal textarea {
  padding: 7px 10px; border: 1px solid #d1d5db; border-radius: 6px;
  font-size: 14px; outline: none; font-family: inherit;
}
.modal input:focus, .modal select:focus, .modal textarea:focus {
  border-color: #6366f1; box-shadow: 0 0 0 2px rgba(99,102,241,0.2);
}
.form-row { display: flex; gap: 12px; }
.form-group { flex: 1; display: flex; flex-direction: column; gap: 4px; }
.form-group label { font-size: 13px; }
.modal-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 8px; }

.loading, .empty {
  text-align: center; padding: 48px; color: #6b7280;
}
.text-muted { color: #9ca3af; font-size: 13px; }
</style>
