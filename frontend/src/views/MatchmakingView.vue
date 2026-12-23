<template>
  <div class="min-h-[100dvh] bg-canvas flex items-center justify-center px-4 py-6 pb-safe pt-safe">
    <div class="max-w-md w-full">
      <div class="hb-card p-6 sm:p-8 text-center">
        <!-- Animated Quibble Mascot -->
        <div class="mb-5 flex justify-center">
          <div class="relative">
            <div class="absolute inset-0 rounded-2xl bg-buzzer/30 animate-ping"></div>
            <QuibbleLogo size="lg" icon-only class="relative z-10" />
          </div>
        </div>

        <h1 class="text-2xl sm:text-3xl font-extrabold text-ink mb-1.5">Grab a seat!</h1>
        <p class="text-sm sm:text-base text-ink-muted font-medium mb-5">Waiting on a worthy challenger...</p>

        <!-- Error Banner -->
        <div v-if="gameStore.errorMessage" class="mb-4 p-3.5 rounded-2xl bg-buzzer text-ink font-bold text-sm">
          {{ gameStore.errorMessage }}
        </div>

        <!-- Quiz Info -->
        <div v-if="selectedQuiz" class="p-4 sm:p-5 mb-4 rounded-2xl bg-lavender-soft border border-lavender-border">
          <h2 class="text-lg sm:text-xl font-extrabold text-ink mb-2">{{ selectedQuiz.title }}</h2>
          <div class="flex flex-wrap gap-2 justify-center">
            <span class="px-3 py-1 rounded-full bg-lemon text-ink text-xs font-extrabold">
              {{ selectedQuiz.category }}
            </span>
            <span class="px-3 py-1 rounded-full bg-sky text-ink text-xs font-extrabold uppercase">
              {{ selectedQuiz.difficulty }}
            </span>
            <span v-if="selectedQuiz.question_count" class="px-3 py-1 rounded-full bg-mint text-ink text-xs font-extrabold">
              {{ selectedQuiz.question_count }} Qs
            </span>
          </div>
        </div>

        <!-- Queue Timer -->
        <div class="mb-5 p-3.5 sm:p-4 rounded-2xl bg-white border-2 border-lavender-border">
          <p class="text-xs font-extrabold tracking-wider text-ink-muted uppercase mb-0.5">Time in queue</p>
          <p class="text-2xl sm:text-3xl font-extrabold text-grape">{{ queueTime }}s</p>
        </div>

        <!-- Bot Opponent Fallback -->
        <div class="space-y-2.5">
          <button
            @click="playVsBot"
            class="w-full text-sm sm:text-base"
            :class="gameStore.botOfferAvailable || queueTime >= 15 ? 'hb-btn-lemon' : 'hb-btn-sky'"
          >
            <Bot class="w-4 h-4 sm:w-5 sm:h-5" :stroke-width="2.4" />
            <span>{{ gameStore.botOfferAvailable || queueTime >= 15 ? 'No one yet — play QuizBot!' : 'Play vs QuizBot instead' }}</span>
          </button>

          <button @click="cancelQueue" class="w-full hb-btn-outline text-sm sm:text-base">
            Leave queue
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Bot } from 'lucide-vue-next'
import { useGameStore } from '../store/game'
import { useQuizStore } from '../store/quizzes'
import QuibbleLogo from '../components/QuibbleLogo.vue'

const route = useRoute()
const router = useRouter()
const gameStore = useGameStore()
const quizStore = useQuizStore()

const quizId = parseInt(route.params.quizId, 10)
const selectedQuiz = ref(null)
const queueTime = ref(0)
let queueTimer = null

onMounted(async () => {
  try {
    selectedQuiz.value = await quizStore.getQuiz(quizId)
  } catch (error) {
    console.error('Failed to load quiz details:', error)
  }

  gameStore.initializeWebSocket()
  gameStore.joinQueue(quizId)

  queueTimer = setInterval(() => {
    queueTime.value++
  }, 1000)
})

watch(() => gameStore.gameStatus, (newStatus) => {
  if (newStatus === 'matched' && gameStore.matchId) {
    router.push(`/game/${gameStore.matchId}`)
  }
})

onBeforeUnmount(() => {
  if (queueTimer) {
    clearInterval(queueTimer)
    queueTimer = null
  }
  if (gameStore.gameStatus === 'queued') {
    gameStore.leaveQueue()
  }
})

const playVsBot = () => {
  gameStore.startBotMatch(quizId)
}

const cancelQueue = () => {
  gameStore.leaveQueue()
  router.push('/quizzes')
}
</script>
