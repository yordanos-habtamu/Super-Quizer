<template>
  <div
    v-if="gameStore.incomingChallenge"
    class="fixed inset-0 z-50 bg-ink/60 backdrop-blur-sm flex items-end sm:items-center justify-center sm:p-4"
  >
    <div class="bg-white rounded-t-3xl sm:rounded-3xl p-6 sm:p-7 pb-safe sm:pb-7 max-w-md w-full shadow-2xl text-center border-t-2 sm:border-2 border-ink">
      <div class="sm:hidden w-12 h-1.5 bg-lavender-border rounded-full mx-auto mb-4"></div>
      <div class="w-14 h-14 sm:w-16 sm:h-16 mx-auto mb-3 sm:mb-4 rounded-2xl bg-lemon text-ink flex items-center justify-center shadow-[0_4px_0_#C99E10]">
        <Repeat v-if="gameStore.incomingChallenge.is_rematch" class="w-7 h-7 sm:w-8 sm:h-8" :stroke-width="2.5" />
        <Swords v-else class="w-7 h-7 sm:w-8 sm:h-8" :stroke-width="2.5" />
      </div>
      <h2 class="text-xl sm:text-2xl font-extrabold text-ink mb-2">
        {{ gameStore.incomingChallenge.is_rematch ? 'Up for a rematch?' : 'You’ve been challenged!' }}
      </h2>
      <p class="text-sm sm:text-base text-ink-muted mb-5 sm:mb-6">
        <span class="font-extrabold text-grape">{{ gameStore.incomingChallenge.from_username }}</span>
        wants to face off in
        <span class="font-extrabold text-ink">"{{ gameStore.incomingChallenge.quiz_title }}"</span>.
      </p>
      <div class="flex flex-col-reverse sm:flex-row gap-2.5 sm:gap-3">
        <button @click="gameStore.declineChallenge()" class="w-full sm:flex-1 hb-btn-outline">
          Pass
        </button>
        <button @click="gameStore.acceptChallenge()" class="w-full sm:flex-1 hb-btn-buzzer">
          Accept &amp; Play
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { watch } from 'vue'
import { useRouter } from 'vue-router'
import { Repeat, Swords } from 'lucide-vue-next'
import { useGameStore } from '../store/game'

const router = useRouter()
const gameStore = useGameStore()

watch(() => gameStore.gameStatus, (newStatus) => {
  if (newStatus === 'matched' && gameStore.matchId) {
    const target = `/game/${gameStore.matchId}`
    if (router.currentRoute.value.path !== target) {
      router.push(target)
    }
  }
})
</script>
