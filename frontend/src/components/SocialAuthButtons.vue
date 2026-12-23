<template>
  <div class="space-y-3">
    <div class="relative flex items-center py-1">
      <div class="flex-grow border-t border-lavender-border"></div>
      <span class="mx-3 shrink-0 text-xs font-extrabold uppercase tracking-wider text-ink-muted">
        Or continue with
      </span>
      <div class="flex-grow border-t border-lavender-border"></div>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
      <!-- Google Sign-In -->
      <button
        type="button"
        @click="startProvider('google')"
        :disabled="redirecting !== ''"
        class="hb-btn bg-white text-ink border-2 border-lavender-border shadow-[0_3px_0_#D8CEF5] hover:bg-lavender-soft text-sm w-full"
      >
        <svg class="w-5 h-5 shrink-0" viewBox="0 0 24 24" aria-hidden="true">
          <path fill="#4285F4" d="M23.49 12.27c0-.79-.07-1.54-.2-2.27H12v4.51h6.47a5.53 5.53 0 0 1-2.4 3.63v3.02h3.88c2.27-2.09 3.54-5.17 3.54-8.89z"/>
          <path fill="#34A853" d="M12 24c3.24 0 5.95-1.07 7.94-2.91l-3.88-3.02c-1.07.72-2.45 1.15-4.06 1.15-3.12 0-5.77-2.11-6.71-4.95H1.28v3.12A12 12 0 0 0 12 24z"/>
          <path fill="#FBBC05" d="M5.29 14.27A7.22 7.22 0 0 1 4.91 12c0-.79.14-1.56.38-2.27V6.61H1.28A12 12 0 0 0 0 12c0 1.94.46 3.77 1.28 5.39l4.01-3.12z"/>
          <path fill="#EA4335" d="M12 4.78c1.76 0 3.34.61 4.58 1.8l3.44-3.44C17.95 1.19 15.24 0 12 0A12 12 0 0 0 1.28 6.61l4.01 3.12c.94-2.84 3.59-4.95 6.71-4.95z"/>
        </svg>
        <span>{{ redirecting === 'google' ? 'Opening Google...' : 'Google' }}</span>
      </button>

      <!-- Facebook Sign-In -->
      <button
        type="button"
        @click="startProvider('facebook')"
        :disabled="redirecting !== ''"
        class="hb-btn bg-[#1877F2] text-white shadow-[0_3px_0_#0F56B3] hover:brightness-105 text-sm w-full"
      >
        <svg class="w-5 h-5 shrink-0" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
          <path d="M24 12.07C24 5.41 18.63 0 12 0S0 5.41 0 12.07C0 18.1 4.39 23.1 10.13 24v-8.44H7.08v-3.49h3.05V9.41c0-3.02 1.79-4.69 4.53-4.69 1.31 0 2.68.24 2.68.24v2.96h-1.51c-1.49 0-1.95.93-1.95 1.89v2.26h3.33l-.53 3.49h-2.8V24C19.61 23.1 24 18.1 24 12.07z"/>
        </svg>
        <span>{{ redirecting === 'facebook' ? 'Opening Facebook...' : 'Facebook' }}</span>
      </button>
    </div>

    <div
      v-if="notice"
      class="rounded-2xl bg-lavender-soft border border-lavender-border px-3.5 py-2.5 text-xs font-semibold text-ink-muted text-center"
    >
      {{ notice }}
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '../services/api'

const providers = ref({ google: null, facebook: null })
const redirecting = ref('')
const notice = ref('')

onMounted(async () => {
  try {
    const res = await api.auth.getProviders()
    providers.value = {
      google: !!res.data?.google,
      facebook: !!res.data?.facebook,
    }
  } catch {
    // Allow click-through to backend check if provider probe fails
  }
})

const startProvider = (provider) => {
  notice.value = ''
  if (providers.value[provider] === false) {
    const envHint = provider === 'google'
      ? 'GOOGLE_CLIENT_ID & GOOGLE_CLIENT_SECRET'
      : 'FACEBOOK_APP_ID & FACEBOOK_APP_SECRET'
    notice.value = `${provider === 'google' ? 'Google' : 'Facebook'} sign-in isn't configured yet. Add ${envHint} to your server .env and restart.`
    return
  }
  redirecting.value = provider
  window.location.href = api.auth.getOAuthStartUrl(provider)
}
</script>
