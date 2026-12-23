<template>
  <div class="inline-flex items-center gap-2.5 select-none">
    <!-- Buzzer Mascot App Icon -->
    <div
      class="shrink-0 flex items-center justify-center rounded-2xl"
      :class="[iconBoxClass, iconBgClass]"
    >
      <svg viewBox="0 0 64 64" fill="none" class="w-full h-full">
        <rect x="27" y="12" width="10" height="7" rx="3" fill="#FFD43B" />
        <path d="M14 42C14 28 22 18 32 18C42 18 50 28 50 42H14Z" fill="#FF4F8B" />
        <circle cx="26.2" cy="31.5" r="4.6" fill="#FFFFFF" />
        <circle cx="37.8" cy="31.5" r="4.6" fill="#FFFFFF" />
        <circle cx="27.5" cy="31.5" r="2.4" fill="#1E1240" />
        <circle cx="39.1" cy="31.5" r="2.4" fill="#1E1240" />
        <rect x="10" y="40.5" width="44" height="9.5" rx="4.75" fill="#FFD43B" />
      </svg>
    </div>

    <!-- Wordmark -->
    <span
      v-if="!iconOnly"
      class="font-extrabold tracking-tight leading-none"
      :class="[wordmarkSizeClass, wordmarkColorClass]"
    >
      hubbub
    </span>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  size: { type: String, default: 'md' }, // sm, md, lg
  theme: { type: String, default: 'light' }, // light (ink text), dark (lemon text on grape), grape (grape text on lemon)
  iconOnly: { type: Boolean, default: false },
})

const iconBoxClass = computed(() => {
  switch (props.size) {
    case 'sm': return 'w-9 h-9 p-0.5'
    case 'lg': return 'w-14 h-14 p-1'
    default: return 'w-10 h-10 p-0.5'
  }
})

const iconBgClass = computed(() => {
  if (props.theme === 'dark') {
    return 'bg-grape border-2 border-white/80'
  }
  return 'bg-grape shadow-[0_3px_0_#261162]'
})

const wordmarkSizeClass = computed(() => {
  switch (props.size) {
    case 'sm': return 'text-xl'
    case 'lg': return 'text-4xl'
    default: return 'text-2xl'
  }
})

const wordmarkColorClass = computed(() => {
  if (props.theme === 'dark') return 'text-lemon'
  if (props.theme === 'grape') return 'text-grape'
  return 'text-ink'
})
</script>
