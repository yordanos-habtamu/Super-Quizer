<template>
  <div class="min-h-screen bg-gradient-to-br from-gray-900 via-black to-gray-900 p-8">
    <div class="max-w-6xl mx-auto">
      <!-- Header -->
      <div class="mb-8 flex justify-between items-center">
        <div>
          <h1 class="text-5xl font-bold text-white mb-2">Welcome back, {{ authStore.user?.username }}!</h1>
          <p class="text-gray-300 text-xl">Level {{ authStore.user?.level }} | {{ authStore.user?.rank }}</p>
        </div>
        <div class="flex gap-3">
          <button 
            @click="refreshStats"
            :disabled="loading"
            class="px-6 py-3 bg-white/10 hover:bg-white/20 backdrop-blur-lg text-white rounded-lg border border-white/20 transition disabled:opacity-50"
          >
            <span v-if="!loading">🔄 Refresh</span>
            <span v-else>⏳ Loading...</span>
          </button>
          <button 
            @click="logout"
            class="px-6 py-3 bg-red-500/20 hover:bg-red-500/30 backdrop-blur-lg text-white rounded-lg border border-red-500/50 transition"
          >
            Logout
          </button>
        </div>
      </div>

      <!-- Profile Card -->
      <div class="bg-white/10 backdrop-blur-lg rounded-2xl p-8 border border-white/20 mb-8">
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
          <div class="text-center">
            <p class="text-gray-300 mb-2">XP</p>
            <p class="text-4xl font-bold text-yellow-400">{{ authStore.user?.xp || 0 }}</p>
          </div>
          <div class="text-center">
            <p class="text-gray-300 mb-2">Level</p>
            <p class="text-4xl font-bold text-green-400">{{ authStore.user?.level || 1 }}</p>
          </div>
          <div class="text-center">
            <p class="text-gray-300 mb-2">Rank</p>
            <p class="text-4xl font-bold text-orange-400">{{ authStore.user?.rank || 'Beginner' }}</p>
          </div>
        </div>
      </div>

      <!-- Quick Play Button -->
      <div class="mb-6">
        <button 
          @click="quickPlay"
          class="w-full bg-gradient-to-r from-green-600 to-emerald-600 text-white font-bold py-6 rounded-2xl text-2xl hover:from-green-700 hover:to-emerald-700 transition transform hover:scale-105 shadow-lg"
        >
          🎮 Quick Play
        </button>
      </div>

      <!-- Leaderboard Button -->
      <div class="mb-4">
        <button 
          @click="goToLeaderboard"
          class="w-full bg-white/10 backdrop-blur-lg text-white font-bold py-4 rounded-2xl text-lg hover:bg-white/20 transition border border-white/20"
        >
          🏆 View Leaderboard
        </button>
      </div>

      <!-- Friends Button -->
      <div class="mb-8">
        <button 
          @click="goToFriends"
          class="w-full bg-white/10 backdrop-blur-lg text-white font-bold py-4 rounded-2xl text-lg hover:bg-white/20 transition border border-white/20"
        >
          👥 Manage Friends
        </button>
      </div>

      <!-- Statistics -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <div class="bg-white/10 backdrop-blur-lg rounded-2xl p-6 border border-white/20">
          <h3 class="text-xl font-bold text-white mb-4">🏆 Total Matches</h3>
          <p class="text-4xl font-bold text-white">{{ stats.totalMatches }}</p>
          <p class="text-gray-400 mt-2">{{ stats.wins }} wins, {{ stats.losses }} losses</p>
        </div>

        <div class="bg-white/10 backdrop-blur-lg rounded-2xl p-6 border border-white/20">
          <h3 class="text-xl font-bold text-white mb-4">✨ Win Rate</h3>
          <p class="text-4xl font-bold text-white">{{ winRatePercent }}%</p>
          <p class="text-gray-400 mt-2">{{ stats.wins }} / {{ stats.totalMatches }} matches</p>
        </div>

        <div class="bg-white/10 backdrop-blur-lg rounded-2xl p-6 border border-white/20">
          <h3 class="text-xl font-bold text-white mb-4">🔥 Current Streak</h3>
          <p class="text-4xl font-bold text-white">{{ stats.currentStreak }}</p>
          <p class="text-gray-400 mt-2">Best: {{ stats.bestStreak }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onActivated, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '../store/auth'
import api from '../services/api'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

const stats = ref({
  totalMatches: 0,
  wins: 0,
  losses: 0,
  currentStreak: 0,
  bestStreak: 0
})

const loading = ref(false)

const winRatePercent = computed(() => {
  if (stats.value.totalMatches === 0) return 0
  return Math.round((stats.value.wins / stats.value.totalMatches) * 100)
})

onMounted(async () => {
  authStore.loadUserFromStorage()
  await fetchUserStats()
})

onActivated(async () => {
  await fetchUserStats()
})

watch(() => route.path, async (newPath) => {
  if (newPath === '/dashboard') {
    await fetchUserStats()
  }
})

const fetchUserStats = async () => {
  loading.value = true
  try {
    const response = await api.users.getStats()
    const data = response.data
    
    stats.value = {
      totalMatches: data.total_matches || 0,
      wins: data.wins || 0,
      losses: data.losses || 0,
      currentStreak: data.current_streak || 0,
      bestStreak: data.longest_streak || 0
    }
  } catch (error) {
    console.error('Failed to fetch user stats:', error)
  } finally {
    loading.value = false
  }
}

const logout = () => {
  authStore.logout()
  router.push('/login')
}

const quickPlay = () => {
  router.push('/quizzes')
}

const goToLeaderboard = () => {
  router.push('/leaderboard')
}

const goToFriends = () => {
  router.push('/friends')
}

const refreshStats = async () => {
  await fetchUserStats()
}
</script>
