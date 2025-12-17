<template>
  <div class="min-h-screen bg-gradient-to-br from-gray-900 via-black to-gray-900 flex items-center justify-center p-4">
    <div class="max-w-2xl w-full">
      <div class="bg-white/10 backdrop-blur-lg rounded-2xl p-8 border border-white/20">
        <!-- Winner/Loser Display -->
        <div v-if="isWinner" class="text-center mb-8">
          <div class="text-8xl mb-4">🏆</div>
          <h1 class="text-6xl font-bold text-yellow-400 mb-2">Victory!</h1>
          <p class="text-2xl text-white">You won the match!</p>
        </div>
        <div v-else-if="isTie" class="text-center mb-8">
          <div class="text-8xl mb-4">🤝</div>
          <h1 class="text-6xl font-bold text-gray-300 mb-2">It's a Tie!</h1>
          <p class="text-2xl text-white">Great game!</p>
        </div>
        <div v-else class="text-center mb-8">
          <div class="text-8xl mb-4">💪</div>
          <h1 class="text-6xl font-bold text-red-400 mb-2">Good Fight!</h1>
          <p class="text-2xl text-white">Next time!</p>
        </div>

        <!-- Final Scores -->
        <div class="grid grid-cols-2 gap-4 mb-8">
          <div 
            class="p-6 rounded-xl backdrop-blur-lg border text-center"
            :class="isWinner ? 'bg-green-500/20 border-green-500/50' : 'bg-white/5 border-white/20'"
          >
            <p class="text-sm font-bold mb-2" :class="isWinner ? 'text-green-300' : 'text-gray-400'">YOUR SCORE</p>
            <p class="text-5xl font-bold" :class="isWinner ? 'text-green-400' : 'text-white'">
              {{ gameStore.yourScore }}
            </p>
          </div>
          <div 
            class="p-6 rounded-xl backdrop-blur-lg border text-center"
            :class="!isWinner && !isTie ? 'bg-red-500/20 border-red-500/50' : 'bg-white/5 border-white/20'"
          >
            <p class="text-sm font-bold mb-2" :class="!isWinner && !isTie ? 'text-red-300' : 'text-gray-400'">OPPONENT</p>
            <p class="text-5xl font-bold" :class="!isWinner && !isTie ? 'text-red-400' : 'text-white'">
              {{ gameStore.opponentScore }}
            </p>
          </div>
        </div>

        <!-- XP Earned -->
        <div v-if="xpEarned" class="p-6 bg-yellow-500/20 border border-yellow-500/50 rounded-xl text-center mb-8 backdrop-blur-lg">
          <p class="text-sm font-bold text-yellow-300 mb-2">XP EARNED</p>
          <p class="text-4xl font-bold text-yellow-400">+{{ xpEarned }} XP</p>
        </div>

        <!-- Match Stats -->
        <div class="bg-white/5 border border-white/20 rounded-xl p-6 mb-8 backdrop-blur-lg">
          <h3 class="text-2xl font-bold text-white mb-4">Match Stats</h3>
          <div class="grid grid-cols-3 gap-4 text-center">
            <div>
              <p class="text-gray-400 mb-1 font-bold text-sm">Duration</p>
              <p class="text-xl font-bold text-white">{{ matchDuration }}</p>
            </div>
            <div>
              <p class="text-gray-400 mb-1 font-bold text-sm">Questions</p>
              <p class="text-xl font-bold text-white">{{ gameStore.totalQuestions }}</p>
            </div>
            <div>
              <p class="text-gray-400 mb-1 font-bold text-sm">Accuracy</p>
              <p class="text-xl font-bold text-white">--</p>
            </div>
          </div>
        </div>

        <!-- Action Buttons -->
        <div class="flex gap-4">
          <button 
            @click="playAgain"
            class="flex-1 bg-gradient-to-r from-green-600 to-emerald-600 hover:from-green-700 hover:to-emerald-700 text-white font-bold py-4 rounded-lg text-lg transition transform hover:scale-105"
          >
            🎮 Play Again
          </button>
          <button 
            @click="goToDashboard"
            class="flex-1 bg-white/10 hover:bg-white/20 backdrop-blur-lg text-white font-bold py-4 rounded-lg text-lg border border-white/20 transition"
          >
            📊 Dashboard
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useGameStore } from '../store/game'
import { useAuthStore } from '../store/auth'

const router = useRouter()
const gameStore = useGameStore()
const authStore = useAuthStore()

const isWinner = computed(() => {
  if (gameStore.yourScore === gameStore.opponentScore) {
    return false
  }
  return gameStore.yourScore > gameStore.opponentScore
})

const isTie = computed(() => {
  return gameStore.yourScore === gameStore.opponentScore
})

const matchDuration = computed(() => {
  return '2:45'
})

const xpEarned = computed(() => {
  return isWinner.value ? 150 : 75
})

const playAgain = () => {
  gameStore.resetGame()
  router.push('/quizzes')
}

const goToDashboard = () => {
  gameStore.resetGame()
  router.push('/dashboard')
}

onMounted(async () => {
  if (!gameStore.matchId) {
    router.push('/dashboard')
    return
  }
  
  // Refresh user data to get updated XP, level, and rank
  await authStore.refreshUser()
})
</script>

