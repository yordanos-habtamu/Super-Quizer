<template>
  <component :is="iconComponent" :class="sizeClass" :stroke-width="strokeWidth" />
</template>

<script setup>
import { computed } from 'vue'
import {
  Trophy,
  Flame,
  Pencil,
  Users,
  Shield,
  Brain,
  Zap,
  CheckCircle2,
  Award,
} from 'lucide-vue-next'

const props = defineProps({
  name: { type: String, default: '' },
  icon: { type: String, default: '' },
  sizeClass: { type: String, default: 'w-6 h-6' },
  strokeWidth: { type: Number, default: 2.4 },
})

const iconComponent = computed(() => {
  const key = (props.name || '').toLowerCase()
  if (key.includes('first win') || props.icon === '🏆') return Trophy
  if (key.includes('streak') || props.icon === '🔥') return Flame
  if (key.includes('creator') || key.includes('quiz') || props.icon === '✍️') return Pencil
  if (key.includes('social') || key.includes('friend') || props.icon === '🦋') return Users
  if (key.includes('club') || props.icon === '🏰') return Shield
  if (key.includes('trivia') || key.includes('expert') || props.icon === '🧠') return Brain
  if (key.includes('speed') || props.icon === '⚡') return Zap
  if (key.includes('perfect') || props.icon === '💯') return CheckCircle2
  return Award
})
</script>
