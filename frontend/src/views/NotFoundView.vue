<template>
  <div class="min-h-screen bg-canvas flex items-center justify-center p-6">
    <div class="max-w-md w-full hb-card p-8 text-center space-y-5">
      <div class="flex justify-center">
        <QuibbleLogo size="lg" icon-only />
      </div>
      <div>
        <h1 class="text-5xl font-extrabold text-grape mb-2">404</h1>
        <p class="text-ink-muted font-medium">Looks like that room wandered off.</p>
      </div>
      <router-link
        :to="authStore.isAuthenticated ? '/dashboard' : '/login'"
        class="hb-btn-buzzer"
      >
        {{ authStore.isAuthenticated ? 'Back to Home' : 'Go to Login' }}
      </router-link>
    </div>
  </div>
</template>

<script setup>
import { useAuthStore } from '../store/auth'
import QuibbleLogo from '../components/QuibbleLogo.vue'

const authStore = useAuthStore()
</script>
