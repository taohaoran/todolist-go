<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const auth = useAuthStore()

const username = ref('')
const password = ref('')
const confirm = ref('')
const error = ref('')
const loading = ref(false)

async function handleRegister() {
  error.value = ''
  if (password.value !== confirm.value) {
    error.value = '两次密码不一致'
    return
  }
  loading.value = true
  try {
    await auth.doRegister(username.value, password.value)
    router.push('/login')
  } catch (err) {
    error.value = err.response?.data?.message || '注册失败'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="auth-page">
    <form @submit.prevent="handleRegister" class="auth-card">
      <h2>注册</h2>

      <p v-if="error" class="error-msg">{{ error }}</p>

      <label>用户名</label>
      <input v-model="username" type="text" placeholder="2-64个字符" required />

      <label>密码</label>
      <input v-model="password" type="password" placeholder="至少6位" required />

      <label>确认密码</label>
      <input v-model="confirm" type="password" placeholder="再次输入密码" required />

      <button type="submit" :disabled="loading" class="btn-primary">
        {{ loading ? '注册中...' : '注册' }}
      </button>

      <p class="switch-link">
        已有账号？
        <router-link to="/login">去登录</router-link>
      </p>
    </form>
  </div>
</template>

<style scoped>
.auth-page {
  display: flex;
  justify-content: center;
  padding-top: 80px;
}
.auth-card {
  background: #fff;
  padding: 32px;
  border-radius: 8px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  width: 100%;
  max-width: 400px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.auth-card h2 { text-align: center; margin-bottom: 8px; }
label { font-size: 14px; font-weight: 500; color: #374151; }
input {
  padding: 8px 12px; border: 1px solid #d1d5db; border-radius: 6px;
  font-size: 14px; outline: none;
}
input:focus { border-color: #6366f1; box-shadow: 0 0 0 2px rgba(99, 102, 241, 0.2); }
.btn-primary {
  padding: 10px; background: #6366f1; color: #fff;
  border: none; border-radius: 6px; font-size: 15px; cursor: pointer; margin-top: 4px;
}
.btn-primary:hover { background: #4f46e5; }
.btn-primary:disabled { opacity: 0.6; cursor: not-allowed; }
.error-msg {
  background: #fef2f2; color: #dc2626; padding: 8px 12px; border-radius: 6px; font-size: 14px;
}
.switch-link {
  text-align: center; font-size: 14px; color: #6b7280; margin-top: 4px;
}
.switch-link a { color: #6366f1; text-decoration: none; }
.switch-link a:hover { text-decoration: underline; }
</style>
