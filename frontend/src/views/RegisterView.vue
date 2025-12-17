<template>
  <div class="min-h-screen bg-gradient-to-br from-purple-900 via-blue-900 to-indigo-900 flex items-center justify-center p-4">
    <div class="max-w-md w-full">
      <!-- Logo/Title -->
      <div class="text-center mb-8">
        <h1 class="text-5xl font-bold text-white mb-2">QuizMaster</h1>
        <p class="text-gray-300">Join the ultimate trivia challenge</p>
      </div>

      <!-- Register Card -->
      <div class="bg-white/10 backdrop-blur-lg rounded-2xl shadow-2xl p-8 border border-white/20">
        <h2 class="text-3xl font-bold text-white mb-6">Create Account</h2>
        
        <!-- Error Message -->
        <div v-if="errorMessage" class="bg-red-500/20 border border-red-500 text-red-200 px-4 py-3 rounded-lg mb-4">
          {{ errorMessage }}
        </div>

        <form @submit.prevent="handleRegister">
          <!-- Username -->
          <div class="mb-4">
            <label class="block text-gray-200 text-sm font-semibold mb-2">Username</label>
            <input 
              v-model="username"
              type="text" 
              required
              class="w-full px-4 py-3 bg-white/20 border border-white/30 rounded-lg text-white placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-purple-500 transition"
              placeholder="Choose a username"
            />
          </div>

          <!-- Email -->
          <div class="mb-4">
            <label class="block text-gray-200 text-sm font-semibold mb-2">Email</label>
            <input 
              v-model="email"
              type="email" 
              required
              class="w-full px-4 py-3 bg-white/20 border border-white/30 rounded-lg text-white placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-purple-500 transition"
              placeholder="your@email.com"
            />
          </div>

          <!-- Password -->
          <div class="mb-6">
            <label class="block text-gray-200 text-sm font-semibold mb-2">Password</label>
            <input 
              v-model="password"
              type="password" 
              required
              minlength="6"
              class="w-full px-4 py-3 bg-white/20 border border-white/30 rounded-lg text-white placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-purple-500 transition"
              placeholder="At least 6 characters"
            />
          </div>

          <!-- Register Button -->
          <button 
            type="submit"
            :disabled="isLoading"
            class="w-full bg-gradient-to-r from-purple-600 to-blue-600 text-white font-bold py-3 px-4 rounded-lg hover:from-purple-700 hover:to-blue-700 transition duration-300 transform hover:scale-105 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ isLoading ? 'Creating account...' : 'Sign Up' }}
          </button>
        </form>

        <!-- Login Link -->
        <div class="mt-6 text-center">
          <p class="text-gray-300">
            Already have an account? 
            <router-link to="/login" class="text-purple-400 hover:text-purple-300 font-semibold">
              Login
            </router-link>
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../store/auth'

const router = useRouter()
const authStore = useAuthStore()

const username = ref('')
const email = ref('')
const password = ref('')
const errorMessage = ref('')
const isLoading = ref(false)

const handleRegister = async () => {
  errorMessage.value = ''
  isLoading.value = true

  const result = await authStore.register(username.value, email.value, password.value)
  
  if (result.success) {
    router.push('/dashboard')
  } else {
    errorMessage.value = result.error
  }
  
  isLoading.value = false
}
</script>
