<template>
  <div
    class="rounded-2xl flex items-center justify-center font-extrabold overflow-hidden shrink-0 select-none"
    :class="[sizeClass, bgClass]"
  >
    <img
      v-if="isImageUrl"
      :src="avatar"
      :alt="username"
      class="w-full h-full object-cover"
      @error="imgFailed = true"
    />
    <component
      v-else-if="presetIcon"
      :is="presetIcon"
      :class="iconSizeClass"
      :stroke-width="2.4"
    />
    <span v-else :class="initialSizeClass">{{ initial }}</span>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { AVATAR_PRESETS } from '../constants/avatars'

const DEFAULT_PALETTE = [
  'bg-lemon text-ink',
  'bg-mint text-ink',
  'bg-sky text-ink',
  'bg-buzzer text-ink',
]

const props = defineProps({
  avatar: { type: String, default: '' },
  username: { type: String, default: '?' },
  size: { type: String, default: 'md' }, // sm, md, lg, xl
})

const imgFailed = ref(false)
watch(() => props.avatar, () => {
  imgFailed.value = false
})

const matchedPreset = computed(() =>
  AVATAR_PRESETS.find((p) => p.id === props.avatar) || null
)

const isImageUrl = computed(() =>
  !imgFailed.value &&
  props.avatar &&
  (props.avatar.startsWith('http://') || props.avatar.startsWith('https://'))
)

const presetIcon = computed(() => matchedPreset.value?.icon || null)

const bgClass = computed(() => {
  if (matchedPreset.value) return matchedPreset.value.bg
  const code = (props.username || '?').charCodeAt(0) || 0
  return DEFAULT_PALETTE[code % DEFAULT_PALETTE.length]
})

const initial = computed(() => (props.username?.charAt(0) || '?').toUpperCase())

const sizeClass = computed(() => {
  switch (props.size) {
    case 'sm': return 'w-9 h-9'
    case 'lg': return 'w-14 h-14'
    case 'xl': return 'w-20 h-20 rounded-3xl'
    default: return 'w-11 h-11'
  }
})

const iconSizeClass = computed(() => {
  switch (props.size) {
    case 'sm': return 'w-4 h-4'
    case 'lg': return 'w-7 h-7'
    case 'xl': return 'w-10 h-10'
    default: return 'w-5 h-5'
  }
})

const initialSizeClass = computed(() => {
  switch (props.size) {
    case 'sm': return 'text-sm'
    case 'lg': return 'text-2xl'
    case 'xl': return 'text-3xl'
    default: return 'text-lg'
  }
})
</script>
