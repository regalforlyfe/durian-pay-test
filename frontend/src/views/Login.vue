<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { login } from '../services/auth'
import { useAuthStore } from '../stores/auth'
import { Eye, EyeClosed } from 'lucide-vue-next'

const router = useRouter()
const auth = useAuthStore()

const email = ref('')
const password = ref('')
const error = ref<string | null>(null)
const loading = ref(false)

// Added: toggle password visibility
const showPassword = ref(false)

async function onSubmit() {
  error.value = null
  loading.value = true
  try {
    const { token, role, email: userEmail } = await login(email.value, password.value)
    auth.setAuth(token, role, userEmail)
    await router.push('/dashboard')
  } catch (err: any) {
    error.value = err?.message || 'Login failed'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="min-h-screen flex items-center justify-center bg-[#9da8b6] p-4 font-sans">

    <div
      class=" bg-linear-to-b from-[#c3c3c1] to-[#f9dba9] w-full max-w-[90vw] rounded-[3rem] overflow-hidden flex flex-col md:flex-row shadow-2xl min-h-[90vh]">

      <div class="flex-1 p-8 md:p-16 flex flex-col justify-center relative">

        <div class="max-w-xs mx-auto w-full text-center">
          <h2 class="text-3xl font-semibold text-gray-800 mb-2">Welcome Back</h2>
          <p class="text-gray-500 text-sm mb-8">Please enter your details to sign in</p>

          <form @submit.prevent="onSubmit" class="space-y-5">
            <div class="text-left">
              <label class="block text-xs font-medium text-gray-500 ml-4 mb-1">Email</label>
              <input v-model="email" type="email" placeholder="Enter your email"
                class="w-full px-5 py-3 rounded-2xl bg-[#f3efe2] border-none focus:ring-2 focus:ring-yellow-400 outline-none transition-all" />
            </div>

            <div class="text-left">
              <label class="block text-xs font-medium text-gray-500 ml-4 mb-1">Password</label>
              <div class="relative">
                <input v-model="password" :type="showPassword ? 'text' : 'password'" placeholder="••••••••••••"
                  class="w-full px-5 py-3 rounded-2xl bg-[#f3efe2] border-none focus:ring-2 focus:ring-yellow-400 outline-none transition-all" />
                <span role="button" tabindex="0" :aria-pressed="showPassword" @click="showPassword = !showPassword"
                  @keydown.enter.prevent="showPassword = !showPassword"
                  class="absolute right-4 top-3.5 opacity-30 cursor-pointer select-none"
                  :title="showPassword ? 'Hide password' : 'Show password'">
                  <EyeClosed v-if="showPassword" class="w-5 h-5 text-gray-500" />
                  <Eye v-else class="w-5 h-5 text-gray-500" />
                </span>
              </div>
            </div>

            <button :disabled="loading"
              class="w-full bg-[#f6d87e] hover:bg-[#f3cc5a] text-gray-800 font-bold py-3 rounded-2xl shadow-sm transition-transform active:scale-95 disabled:opacity-50 mt-4">
              {{ loading ? 'Signing in...' : 'Submit' }}
            </button>
          </form>
          <p v-if="error" class="text-xs text-red-500 mt-4">{{ error }}</p>
        </div>
      </div>

      <div class="hidden md:block flex-1 p-4">
        <div class="w-full h-full rounded-[2.5rem] overflow-hidden relative group">
          <img src="https://images.unsplash.com/photo-1522071820081-009f0129c71c?auto=format&fit=crop&q=80&w=2070"
            class="object-cover h-full w-full transition-transform duration-700 group-hover:scale-105"
            alt="Team working" />
        </div>
      </div>

    </div>
  </div>
</template>