<template>
  <div class="min-h-screen bg-gradient-to-br from-purple-900 via-blue-900 to-indigo-900 p-4">
    <div class="max-w-4xl mx-auto py-8">
      <!-- Header: Progress & Timer -->
      <div class="mb-8 flex justify-between items-center">
        <!-- Question Progress -->
        <div class="text-white">
          <span class="text-4xl font-bold">{{ gameStore.questionNum }}</span>
          <span class="text-2xl text-gray-300">/{{ gameStore.totalQuestions }}</span>
        </div>

        <!-- Circular Timer -->
        <div class="relative w-24 h-24">
          <svg class="transform -rotate-90 w-24 h-24">
            <circle
              cx="48"
              cy="48"
              r="40"
              stroke="currentColor"
              stroke-width="6"
              fill="transparent"
              class="text-white/20"
            />
            <circle
              cx="48"
              cy="48"
              r="40"
              stroke="currentColor"
              stroke-width="6"
              fill="transparent"
              :stroke-dasharray="circumference"
              :stroke-dashoffset="timerOffset"
              class="text-yellow-400 transition-all duration-1000"
            />
          </svg>
          <div class="absolute inset-0 flex items-center justify-center">
            <span class="text-3xl font-bold text-white">{{ gameStore.timeRemaining }}</span>
          </div>
        </div>

        <!-- Streak Indicator -->
        <div v-if="gameStore.streak >= 3" class="text-white">
          <div class="text-center">
            <div class="text-4xl">🔥</div>
            <div class="text-xl font-bold">{{ gameStore.streak }}x</div>
          </div>
        </div>
      </div>

      <!-- Scoreboard -->
      <div class="grid grid-cols-2 gap-4 mb-8">
        <!-- Your Score -->
        <div class="bg-white/10 backdrop-blur-lg rounded-2xl p-6 border-2 border-green-500/50">
          <p class="text-gray-300 mb-1">You</p>
          <p class="text-4xl font-bold text-white">{{ gameStore.yourScore }}</p>
        </div>

        <!-- Opponent Score -->
        <div class="bg-white/10 backdrop-blur-lg rounded-2xl p-6 border-2 border-red-500/50">
          <p class="text-gray-300 mb-1">Opponent</p>
          <p class="text-4xl font-bold text-white">{{ gameStore.opponentScore }}</p>
        </div>
      </div>

      <!-- Question Card -->
      <div v-if="gameStore.currentQuestion" class="bg-white/10 backdrop-blur-lg rounded-2xl p-8 border border-white/20 mb-6">
        <h2 class="text-3xl font-bold text-white mb-8">{{ gameStore.currentQuestion.text }}</h2>

        <!-- Answer Options -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <button
            v-for="(option, index) in gameStore.currentQuestion.options"
            :key="index"
            @click="submitAnswer(index)"
            :disabled="gameStore.answered"
            :class="getOptionClass(index)"
            class="p-6 rounded-xl font-bold text-lg transition transform hover:scale-105 disabled:cursor-not-allowed"
          >
            {{ option }}
          </button>
        </div>
      </div>

      <!-- Answer Feedback -->
      <div v-if="gameStore.lastAnswer" class="bg-white/10 backdrop-blur-lg rounded-2xl p-6 border border-white/20 text-center">
        <div v-if="gameStore.lastAnswer.correct" class="text-green-400">
          <div class="text-5xl mb-2">✓</div>
          <p class="text-2xl font-bold">Correct!</p>
          <p class="text-xl">+{{ gameStore.lastAnswer.pointsEarned }} points</p>
        </div>
        <div v-else class="text-red-400">
          <div class="text-5xl mb-2">✗</div>
          <p class="text-2xl font-bold">Incorrect</p>
          <p class="text-xl">Correct answer: {{ gameStore.currentQuestion.options[gameStore.lastAnswer.correctAnswer] }}</p>
        </div>
      </div>

      <!-- Waiting State -->
      <div v-if="gameStore.gameStatus === 'matched'" class="text-center text-white text-2xl">
        Get ready! Match starting soon...
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, watch, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useGameStore } from '../store/game'

const router = useRouter()
const route = useRoute()
const gameStore = useGameStore()

const circumference = 2 * Math.PI * 40

const timerOffset = computed(() => {
  const progress = gameStore.timeRemaining / 15 // assuming 15s per question
  return circumference * (1 - progress)
})

onMounted(() => {
  gameStore.initializeWebSocket()
})

// Watch for match completion
watch(() => gameStore.gameStatus, (newStatus) => {
  if (newStatus === 'completed') {
    router.push(`/results/${gameStore.matchId}`)
  }
})

const submitAnswer = (index) => {
  if (!gameStore.answered) {
    gameStore.submitAnswer(index)
  }
}

const getOptionClass = (index) => {
  if (!gameStore.answered) {
    return 'bg-white/20 hover:bg-white/30 border-2 border-white/30 text-white'
  }
  
  if (gameStore.lastAnswer) {
    if (index === gameStore.lastAnswer.correctAnswer) {
      return 'bg-green-500/30 border-2 border-green-500 text-green-100'
    }
    // Show user's wrong answer in red if they got it wrong
    // Note: We'd need to track which option the user selected
  }
  
  return 'bg-white/10 border-2 border-white/20 text-gray-400'
}
</script>
