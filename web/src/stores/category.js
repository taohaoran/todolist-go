import { defineStore } from 'pinia'
import { ref } from 'vue'
import * as categoryApi from '../api/category'

export const useCategoryStore = defineStore('category', () => {
  const categories = ref([])
  const loading = ref(false)

  async function load() {
    loading.value = true
    try {
      const res = await categoryApi.fetchCategories()
      categories.value = res.data.data || []
    } finally {
      loading.value = false
    }
  }

  async function create(data) {
    await categoryApi.createCategory(data)
    await load()
  }

  async function update(id, data) {
    await categoryApi.updateCategory(id, data)
    await load()
  }

  async function remove(id) {
    await categoryApi.deleteCategory(id)
    await load()
  }

  return { categories, loading, load, create, update, remove }
})
