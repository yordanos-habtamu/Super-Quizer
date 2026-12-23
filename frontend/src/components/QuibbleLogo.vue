<template>
  <div class="inline-flex items-center gap-2.5 select-none">
    <!-- Quibble Tactile Speech-Bubble Spark Emblem -->
    <div
      class="shrink-0 flex items-center justify-center rounded-2xl overflow-hidden"
      :class="[iconBoxClass, iconBgClass]"
    >
      <img
        src="/quibble-emblem.png"
        alt="quibble emblem"
        class="w-full h-full object-cover block"
      />
    </div>

    <!-- Wordmark -->
    <span
      v-if="!iconOnly"
      class="font-extrabold tracking-tight leading-none"
      :class="[wordmarkSizeClass, wordmarkColorClass]"
    >
      quibble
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
    case 'sm': return 'w-9 h-9'
    case 'lg': return 'w-14 h-14'
    default: return 'w-10 h-10'
  }
})

const iconBgClass = computed(() => {
  if (props.theme === 'dark') {
    return 'bg-grape border-2 border-white/85 shadow-[0_3px_0_#261162]'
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
