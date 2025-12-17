<template>
  <div class="min-h-screen bg-gradient-to-br from-gray-900 via-black to-gray-900 p-8">
    <div class="max-w-6xl mx-auto">
      <!-- Header -->
      <div class="mb-8">
        <h1 class="text-5xl font-bold text-white mb-4">Browse Quizzes</h1>
        <p class="text-gray-300 text-xl">Choose your challenge</p>
      </div>

      <!-- Filters -->
      <div class="bg-white/10 backdrop-blur-lg rounded-2xl p-6 border border-white/20 mb-8">
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <label class="block text-sm font-semibold text-white mb-2">Category</label>
            <select 
              v-model="quizStore.filters.category"
              @change="quizStore.fetchQuizzes()"
              class="w-full p-3 bg-white/5 border border-white/20 rounded-lg text-white backdrop-blur-lg"
            >
              <option value="">All Categories</option>
              <option value="General Knowledge">General Knowledge</option>
              <option value="History">History</option>
              <option value="Geography">Geography</option>
              <option value="Science">Science</option>
              <option value="Technology">Technology</option>
              <option value="Sports">Sports</option>
              <option value="Movies">Movies</option>
              <option value="Music">Music</option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-semibold text-white mb-2">Difficulty</label>
            <select 
              v-model="quizStore.filters.difficulty"
              @change="quizStore.fetchQuizzes()"
              class="w-full p-3 bg-white/5 border border-white/20 rounded-lg text-white backdrop-blur-lg"
            >
              <option value="">All Levels</option>
              <option value="easy">Easy</option>
              <option value="medium">Medium</option>
              <option value="hard">Hard</option>
            </select>
          </div>
        </div>
      </div>

      <!-- Quiz Grid -->
      <div v-if="quizStore.loading" class="text-center py-12">
        <p class="text-2xl font-bold text-white">Loading quizzes...</p>
      </div>

      <div v-else-if="quizStore.quizzes.length === 0" class="text-center py-12">
        <p class="text-2xl font-bold text-gray-400">No quizzes found</p>
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <div 
          v-for="quiz in quizStore.quizzes" 
          :key="quiz.id"
          class="bg-white/10 backdrop-blur-lg rounded-2xl p-6 border border-white/20 hover:border-white/40 transition"
        >
          <div class="mb-4">
            <h3 class="text-2xl font-bold text-white mb-3">{{ quiz.title }}</h3>
            <p class="text-gray-300 mb-4">{{ quiz.description }}</p>
            
            <div class="flex gap-2 mb-4">
              <span 
                class="px-3 py-1 rounded-full text-xs font-bold border"
                :class="{
                  'bg-green-500/20 border-green-500/50 text-green-300': quiz.difficulty === 'easy',
                  'bg-orange-500/20 border-orange-500/50 text-orange-300': quiz.difficulty === 'medium',
                  'bg-red-500/20 border-red-500/50 text-red-300': quiz.difficulty === 'hard'
                }"
              >
                {{ quiz.difficulty?.toUpperCase() }}
              </span>
              <span class="px-3 py-1 bg-yellow-500/20 border border-yellow-500/50 rounded-full text-yellow-300 text-xs font-bold">
                {{ quiz.category?.toUpperCase() }}
              </span>
            </div>
          </div>

          <button 
            @click="playQuiz(quiz.id)"
            class="w-full bg-gradient-to-r from-green-600 to-emerald-600 hover:from-green-700 hover:to-emerald-700 text-white font-bold py-3 rounded-lg transition transform hover:scale-105"
          >
            ▶️ Play Now
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useQuizStore } from '../store/quizzes'

const router = useRouter()
const quizStore = useQuizStore()

onMounted(() => {
  quizStore.fetchQuizzes()
})

const playQuiz = (quizId) => {
  router.push(`/matchmaking/${quizId}`)
}
</script>
