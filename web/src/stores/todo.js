import { defineStore } from 'pinia'
import { ref } from 'vue'
import * as todoApi from '../api/todo'

export const useTodoStore = defineStore('todo', () => {
  const todos = ref([])
  const total = ref(0)
  const loading = ref(false)
  const filter = ref({
    status: '',
    priority: '',
    category_id: undefined,
    search: '',
    sort_by: 'created_at',
    sort_order: 'desc',
    page: 1,
    page_size: 20,
  })

  async function load() {
    loading.value = true
    try {
      const res = await todoApi.fetchTodos(filter.value)
      const data = res.data.data
      todos.value = data.items || []
      total.value = data.total || 0
    } finally {
      loading.value = false
    }
  }

  async function create(data) {
    const res = await todoApi.createTodo(data)
    await load()
    return res.data
  }

  async function update(id, data) {
    const res = await todoApi.updateTodo(id, data)
    await load()
    return res.data
  }

  async function remove(id) {
    await todoApi.deleteTodo(id)
    await load()
  }

  function setFilter(patch) {
    Object.assign(filter.value, patch)
    filter.value.page = 1 // reset to first page on filter change
  }

  return { todos, total, loading, filter, load, create, update, remove, setFilter }
})
