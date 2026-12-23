<template>
  <div class="fixed top-3 inset-x-3 sm:inset-x-auto sm:top-4 sm:right-4 z-50 flex flex-col gap-2.5 sm:max-w-sm sm:w-full pointer-events-none pt-safe">
    <div
      v-for="toast in notifications.toasts"
      :key="toast.id"
      class="pointer-events-auto rounded-2xl px-4 py-3 sm:py-3.5 shadow-lg flex items-start gap-3 transition-all"
      :class="toastClasses(toast.type)"
    >
      <div class="mt-0.5 shrink-0">
        <AchievementIcon v-if="toast.type === 'achievement'" :name="toast.icon" size-class="w-5 h-5" />
        <component v-else :is="defaultIcon(toast.type)" class="w-5 h-5" :stroke-width="2.5" />
      </div>
      <div class="flex-1 min-w-0">
        <p v-if="toast.title" class="font-extrabold text-sm leading-snug">{{ toast.title }}</p>
        <p class="text-xs font-medium mt-0.5 break-words opacity-90">{{ toast.message }}</p>
      </div>
      <button
        @click="notifications.removeToast(toast.id)"
        class="p-1 -mr-1 opacity-75 hover:opacity-100 rounded-lg"
        aria-label="Close notification"
      >
        <X class="w-4 h-4" :stroke-width="2.5" />
      </button>
    </div>
  </div>
</template>

<script setup>
import { CheckCircle2, AlertCircle, Bell, X } from 'lucide-vue-next'
import { useNotificationStore } from '../store/notifications'
import AchievementIcon from './AchievementIcon.vue'

const notifications = useNotificationStore()

const toastClasses = (type) => {
  switch (type) {
    case 'success':
      return 'bg-mint text-ink shadow-[0_4px_0_#199F75]'
    case 'error':
      return 'bg-buzzer text-ink shadow-[0_4px_0_#C92B63]'
    case 'achievement':
      return 'bg-lemon text-ink shadow-[0_4px_0_#C99E10]'
    default:
      return 'bg-ink text-white shadow-[0_4px_0_#0D071D]'
  }
}

const defaultIcon = (type) => {
  if (type === 'success') return CheckCircle2
  if (type === 'error') return AlertCircle
  return Bell
}
</script>
