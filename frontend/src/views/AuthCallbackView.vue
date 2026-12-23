<template>
  <div class="min-h-[100dvh] bg-canvas flex items-center justify-center px-4 py-6 pb-safe pt-safe">
    <div class="max-w-md w-full hb-card p-6 sm:p-8 text-center space-y-5">
      <div class="flex justify-center">
        <QuibbleLogo size="md" theme="light" />
      </div>

      <template v-if="errorMessage">
        <div class="w-14 h-14 mx-auto rounded-2xl bg-buzzer-soft text-buzzer-dark flex items-center justify-center">
          <AlertCircle class="w-7 h-7" :stroke-width="2.4" />
        </div>
        <div>
          <h1 class="text-2xl font-extrabold text-ink">Sign-in couldn’t finish</h1>
          <p class="text-sm text-ink-muted font-medium mt-1.5">{{ errorMessage }}</p>
        </div>
        <router-link to="/login" class="hb-btn-buzzer w-full">
          Back to Log in
        </router-link>
      </template>

      <template v-else>
        <div class="w-14 h-14 mx-auto rounded-2xl bg-lavender text-grape flex items-center justify-center">
          <Loader2 class="w-7 h-7 animate-spin" :stroke-width="2.5" />
        </div>
        <div>
          <h1 class="text-2xl font-extrabold text-ink">Finishing sign-in...</h1>
          <p class="text-sm text-ink-muted font-medium mt-1">
            Grabbing your seat on quibble.
          </p>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { AlertCircle, Loader2 } from 'lucide-vue-next'
import { useAuthStore } from '../store/auth'
import QuibbleLogo from '../components/QuibbleLogo.vue'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const errorMessage = ref('')

onMounted(async () => {
  const errParam = route.query.error
  if (errParam) {
    errorMessage.value = String(errParam)
    return
  }

  const ticket = route.query.ticket
  if (!ticket) {
    errorMessage.value = 'Missing sign-in ticket. Please try signing in again.'
    return
  }

  const result = await authStore.completeOAuth(String(ticket))
  if (result.success) {
    router.replace('/dashboard')
  } else {
    errorMessage.value = result.error || 'Could not complete social sign-in.'
  }
})
</script>
