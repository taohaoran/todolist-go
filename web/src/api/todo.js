import client from './client'

export function fetchTodos(params = {}) {
  return client.get('/todos', { params })
}

export function fetchTodo(id) {
  return client.get(`/todos/${id}`)
}

export function createTodo(data) {
  return client.post('/todos', data)
}

export function updateTodo(id, data) {
  return client.put(`/todos/${id}`, data)
}

export function deleteTodo(id) {
  return client.delete(`/todos/${id}`)
}
