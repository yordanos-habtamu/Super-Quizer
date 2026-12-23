<template>
  <div class="relative">
    <input
      :value="modelValue"
      :type="visible ? 'text' : 'password'"
      v-bind="inputAttrs"
      :class="['hb-input !pr-12', inputClass]"
      @input="emit('update:modelValue', $event.target.value)"
    />
    <button
      type="button"
      @click="visible = !visible"
      :aria-label="visible ? 'Hide password' : 'Show password'"
      :aria-pressed="visible"
      :title="visible ? 'Hide password' : 'Show password'"
      class="absolute inset-y-0 right-1 flex items-center justify-center w-10 my-1 rounded-xl text-ink-muted hover:text-grape hover:bg-lavender-soft active:bg-lavender transition-colors"
    >
      <EyeOff v-if="visible" class="w-5 h-5" :stroke-width="2.2" />
      <Eye v-else class="w-5 h-5" :stroke-width="2.2" />
    </button>
  </div>
</template>

<script setup>
import { ref, computed, useAttrs } from 'vue'
import { Eye, EyeOff } from 'lucide-vue-next'

defineOptions({ inheritAttrs: false })

defineProps({
  modelValue: { type: String, default: '' },
  inputClass: { type: String, default: '' },
})

const emit = defineEmits(['update:modelValue'])
const attrs = useAttrs()
const visible = ref(false)

const inputAttrs = computed(() => {
  const { class: _cls, ...rest } = attrs
  return rest
})
</script>
