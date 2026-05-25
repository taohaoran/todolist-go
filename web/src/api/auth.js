import client from './client'

export function register(username, password) {
  return client.post('/register', { username, password })
}

export function login(username, password) {
  return client.post('/login', { username, password })
}
