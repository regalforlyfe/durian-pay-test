import { defineStore } from 'pinia'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: localStorage.getItem('token') as string | null,
    role: localStorage.getItem('role') as string | null,
    email: localStorage.getItem('email') as string | null,
  }),
  actions: {
    setAuth(token: string, role: string, email: string) {
      this.token = token
      this.role = role
      this.email = email
      localStorage.setItem('token', token)
      localStorage.setItem('role', role)
      localStorage.setItem('email', email)
    },
    clearAuth() {
      this.token = null
      this.role = null
      this.email = null
      localStorage.removeItem('token')
      localStorage.removeItem('role')
      localStorage.removeItem('email')
    },
  },
})
