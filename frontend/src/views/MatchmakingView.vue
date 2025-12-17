<template>
  <div class="min-h-screen bg-[#FAFAFA] flex items-center justify-center p-4">
    <div class="max-w-md w-full">
      <div class="neo-card p-8 bg-white text-center">
        <!-- Finding Opponent Animation -->
        <div class="mb-8">
          <div class="relative w-32 h-32 mx-auto neo-border bg-neo-yellow animate-float">
            <div class="absolute inset-0 flex items-center justify-center">
              <svg class="w-16 h-16 text-black" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="3" d="M12 4.354a4 4 0 110 5.292M15 21H3v-1a6 6 0 0112 0v1zm0 0h6v-1a6 6 0 00-9-5.197M13 7a4 4 0 11-8 0 4 4 0 018 0z" />
              </svg>
            </div>
          </div>
        </div>

        <h2 class="text-4xl font-bold text-black mb-4">FINDING OPPONENT...</h2>
        <p class="text-lg text-gray-700 mb-6 font-bold">SEARCHING FOR A PLAYER</p>

        <!-- Quiz Info -->
        <div v-if="selectedQuiz" class="neo-border p-4 mb-6 bg-neo-blue">
          <h3 class="text-xl font-bold text-white mb-2">{{ selectedQuiz.title?.toUpperCase() }}</h3>
          <div class="flex gap-2 justify-center">
            <span class="px-3 py-1 bg-white neo-border text-black text-xs font-bold">
              {{ selectedQuiz.category?.toUpperCase() }}
            </span>
            <span class="px-3 py-1 bg-neo-yellow neo-border text-black text-xs font-bold">
              {{ selectedQuiz.difficulty?.toUpperCase() }}
            </span>
          </div>
        </div>

        <!-- Queue Stats -->
        <div class="mb-6 p-4 neo-border bg-gray-100">
          <p class="text-sm font-bold text-gray-600 mb-2">TIME IN QUEUE</p>
          <p class="text-3xl font-bold text-black">{{ queueTime }}s</p>
        </div>

        <!-- Cancel Button -->
        <button 
          @click="cancelQueue"
          class="w-full bg-neo-pink neo-button py-4 text-white text-lg"
        >
          ✖️ CANCEL
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, onBeforeUnmount, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useGameStore } from '../store/game'
import { useQuizStore } from '../store/quizzes'
import { useAuthStore } from '../store/auth'

const route = useRoute()
const router = useRouter()
const gameStore = useGameStore()
const quizStore = useQuizStore()
const authStore = useAuthStore()

const quizId = parseInt(route.params.quizId)
const selectedQuiz = ref(null)
const queueTime = ref(0)
let queueTimer = null

onMounted(async () => {
  selectedQuiz.value = await quizStore.getQuiz(quizId)
  gameStore.initializeWebSocket()
  
  const userLevel = authStore.user?.level || 1
  gameStore.joinQueue(quizId, userLevel)
  
  queueTimer = setInterval(() => {
    queueTime.value++
  }, 1000)
})

watch(() => gameStore.gameStatus, (newStatus) => {
  if (newStatus === 'matched') {
    router.push(`/game/${gameStore.matchId}`)
  }
})

onUnmounted(() => {
  if (queueTimer) {
    clearInterval(queueTimer)
  }
  if (gameStore.gameStatus === 'queued') {
    gameStore.leaveQueue()
  }
})

onBeforeUnmount(() => {
  if (gameStore.gameStatus === 'queued') {
    gameStore.leaveQueue()
  }
})

const cancelQueue = () => {
  gameStore.leaveQueue()
  router.push('/quizzes')
}
</script>
