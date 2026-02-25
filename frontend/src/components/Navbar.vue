<template>
  <nav class="bg-white px-6 py-4 flex items-center justify-between border-b border-gray-100">
    <div class="flex items-center gap-8">
      <h1 class="text-2xl font-bold tracking-tight text-gray-900">DurianPay</h1>
    </div>

    <div class="flex items-center gap-6">
      <div class="relative">
        <button
          @click="open = !open"
          class="flex items-center gap-3 pl-6 border-l border-gray-200 cursor-pointer group"
        >
          <img
            src="https://api.dicebear.com/7.x/avataaars/svg?seed=Albert"
            alt="Avatar"
            class="w-10 h-10 rounded-full bg-orange-100 object-cover border border-gray-100"
          />
          <div class="text-left hidden md:block">
            <p class="text-[10px] text-gray-500 leading-none">Hi, Welcome</p>
            <div class="flex items-center gap-1">
              <p class="text-sm font-semibold text-gray-800">{{ auth.email ?? auth.role }}</p>
              <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4 text-gray-400 transition-transform" :class="{ 'rotate-180': open }" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
              </svg>
            </div>
          </div>
        </button>

        <div
          v-if="open"
          class="absolute right-0 mt-2 w-44 bg-white rounded-xl shadow-lg border border-gray-100 py-1 z-50"
        >
          <div class="px-4 py-2 border-b border-gray-100">
            <p class="text-xs text-gray-500">Signed in as</p>
            <p class="text-sm font-medium text-gray-800 truncate">{{ auth.email }}</p>
            <p class="text-xs text-gray-400 capitalize">{{ auth.role }}</p>
          </div>
          <button
            @click="logout"
            class="w-full text-left px-4 py-2 text-sm text-red-500 hover:bg-red-50 transition-colors"
          >
            Logout
          </button>
        </div>
      </div>
    </div>
  </nav>

  <!-- backdrop to close dropdown -->
  <div v-if="open" class="fixed inset-0 z-40" @click="open = false" />
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const router = useRouter()
const open = ref(false)

function logout() {
  open.value = false
  auth.clearAuth()
  router.push('/login')
}
</script>
