<template>
  <div class="min-h-[100dvh] bg-canvas flex items-center justify-center px-4 py-6 pb-safe pt-safe">
    <div class="max-w-md w-full space-y-4 sm:space-y-5">
      <!-- Grape Hero Brand Banner -->
      <div class="bg-grape rounded-3xl p-5 sm:p-7 text-center shadow-[0_6px_0_#261162]">
        <div class="flex justify-center mb-2.5 sm:mb-3">
          <QuibbleLogo size="md" theme="dark" class="sm:hidden" />
          <QuibbleLogo size="lg" theme="dark" class="hidden sm:inline-flex" />
        </div>
        <p class="text-white/90 font-semibold text-sm sm:text-base">
          Friendly debates, settled fast.
        </p>
      </div>

      <!-- Register Card -->
      <div class="hb-card p-5 sm:p-8">
        <h1 class="text-2xl sm:text-3xl font-extrabold text-ink mb-1">Join the buzz</h1>
        <p class="text-ink-muted text-sm mb-5 sm:mb-6">Pick a nickname and start your trivia streak.</p>

        <div
          v-if="errorMessage"
          class="bg-buzzer text-ink font-bold text-sm px-4 py-3 rounded-2xl mb-4 shadow-[0_3px_0_#C92B63]"
        >
          {{ errorMessage }}
        </div>

        <form @submit.prevent="handleRegister" class="space-y-4">
          <div>
            <label class="block text-ink text-sm font-bold mb-1.5">Your nickname</label>
            <input
              v-model="username"
              type="text"
              autocomplete="username"
              required
              minlength="3"
              maxlength="50"
              class="hb-input"
              placeholder="Selam"
            />
          </div>

          <div>
            <label class="block text-ink text-sm font-bold mb-1.5">Email</label>
            <input
              v-model="email"
              type="email"
              autocomplete="email"
              required
              class="hb-input"
              placeholder="you@example.com"
            />
          </div>

          <div>
            <label class="block text-ink text-sm font-bold mb-1.5">Password</label>
            <PasswordInput
              v-model="password"
              autocomplete="new-password"
              required
              minlength="6"
              placeholder="At least 6 characters"
            />
          </div>

          <button
            type="submit"
            :disabled="isLoading"
            class="w-full hb-btn-buzzer text-base sm:text-lg mt-2"
          >
            {{ isLoading ? 'Setting up your seat...' : 'Sign up & play' }}
          </button>
        </form>

        <div class="mt-4">
          <SocialAuthButtons />
        </div>

        <div class="mt-5 sm:mt-6 text-center text-sm text-ink-muted">
          Already have an account?
          <router-link to="/login" class="text-grape hover:underline font-extrabold">
            Log in
          </router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../store/auth'
import QuibbleLogo from '../components/QuibbleLogo.vue'
import SocialAuthButtons from '../components/SocialAuthButtons.vue'
import PasswordInput from '../components/PasswordInput.vue'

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
