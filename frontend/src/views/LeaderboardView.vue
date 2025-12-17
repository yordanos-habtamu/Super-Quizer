<template>
  <div class="min-h-screen bg-gradient-to-br from-gray-900 via-black to-gray-900 p-8">
    <div class="max-w-4xl mx-auto">
      <!-- Header -->
      <div class="mb-8">
        <h1 class="text-5xl font-bold text-white mb-4">🏆 Leaderboard</h1>
        <p class="text-gray-300 text-xl">Top players worldwide</p>
      </div>

      <!-- Tabs -->
      <div class="flex gap-4 mb-8">
        <button 
          @click="activeTab = 'global'"
          class="px-6 py-3 rounded-lg font-bold transition"
          :class="activeTab === 'global' 
            ? 'bg-gradient-to-r from-green-600 to-emerald-600 text-white' 
            : 'bg-white/10 text-gray-300 hover:bg-white/20'"
        >
          🌍 Global
        </button>
        <button 
          @click="activeTab = 'friends'"
          class="px-6 py-3 rounded-lg font-bold transition"
          :class="activeTab === 'friends' 
            ? 'bg-gradient-to-r from-green-600 to-emerald-600 text-white' 
            : 'bg-white/10 text-gray-300 hover:bg-white/20'"
        >
          👥 Friends
        </button>
      </div>

      <!-- User Position Indicator -->
      <div v-if="!loading && userPosition > 0" class="bg-yellow-500/20 backdrop-blur-lg rounded-xl p-4 border border-yellow-500/50 mb-8">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-3">
            <span class="text-3xl">🎯</span>
            <div>
              <p class="text-sm font-semibold text-yellow-300">YOUR POSITION</p>
              <p class="text-2xl font-bold text-white">#{{ userPosition }} out of {{ currentLeaderboard.length }}</p>
            </div>
          </div>
          <div class="text-right">
            <p class="text-sm text-gray-300">{{ currentLeaderboard.length - userPosition }} {{ currentLeaderboard.length - userPosition === 1 ? 'player' : 'players' }} ahead</p>
          </div>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="text-center py-12">
        <p class="text-2xl text-white">Loading leaderboard...</p>
      </div>

      <!-- Leaderboard List -->
      <div v-else class="space-y-3">
        <div 
          v-for="(player, index) in currentLeaderboard" 
          :key="player.user_id"
          class="bg-white/10 backdrop-blur-lg rounded-xl p-5 border transition"
          :class="player.user_id === authStore.user?.id 
            ? 'border-yellow-500/50 bg-yellow-500/10' 
            : 'border-white/20 hover:border-white/40'"
        >
          <div class="flex items-center justify-between">
            <!-- Rank & User Info -->
            <div class="flex items-center gap-4">
              <!-- Rank Badge -->
              <div 
                class="w-12 h-12 rounded-full flex items-center justify-center font-bold text-lg"
                :class="getRankBadgeClass(index + 1)"
              >
                {{ index + 1 }}
              </div>
              
              <!-- User Avatar & Name -->
              <div class="flex items-center gap-3">
                <div class="w-12 h-12 rounded-full bg-gradient-to-br from-green-600 to-emerald-600 flex items-center justify-center text-xl font-bold text-white">
                  {{ player.username?.charAt(0)?.toUpperCase() }}
                </div>
                <div>
                  <h3 class="text-lg font-bold text-white">
                    {{ player.username }}
                    <span v-if="player.user_id === authStore.user?.id" class="text-yellow-400 ml-2">(You)</span>
                  </h3>
                  <p class="text-sm text-gray-400">Level {{ player.level }} • {{ player.rank }}</p>
                </div>
              </div>
            </div>

            <!-- Stats -->
            <div class="flex items-center gap-6">
              <div class="text-right">
                <p class="text-sm text-gray-400">XP</p>
                <p class="text-xl font-bold text-yellow-400">{{ player.xp?.toLocaleString() }}</p>
              </div>
              <div class="text-right">
                <p class="text-sm text-gray-400">Wins</p>
                <p class="text-xl font-bold text-green-400">{{ player.total_wins || 0 }}</p>
              </div>
              <div class="text-right">
                <p class="text-sm text-gray-400">Win Rate</p>
                <p class="text-xl font-bold text-white">{{ calculateWinRate(player) }}%</p>
              </div>
            </div>
          </div>
        </div>

        <!-- Empty State -->
        <div v-if="currentLeaderboard.length === 0" class="text-center py-12 bg-white/10 backdrop-blur-lg rounded-xl border border-white/20">
          <p class="text-2xl text-gray-400">No players found</p>
          <p class="text-gray-500 mt-2">{{ activeTab === 'friends' ? 'Add some friends to see them here!' : 'Be the first to play!' }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useAuthStore } from '../store/auth'
import api from '../services/api'

const authStore = useAuthStore()
const activeTab = ref('global')
const loading = ref(false)
const globalLeaderboard = ref([])
const friendsLeaderboard = ref([])

const currentLeaderboard = computed(() => {
  return activeTab.value === 'global' ? globalLeaderboard.value : friendsLeaderboard.value
})

const userPosition = computed(() => {
  const leaderboard = currentLeaderboard.value
  const index = leaderboard.findIndex(player => player.user_id === authStore.user?.id)
  return index >= 0 ? index + 1 : 0
})

const getRankBadgeClass = (rank) => {
  if (rank === 1) return 'bg-gradient-to-br from-yellow-400 to-yellow-600 text-black'
  if (rank === 2) return 'bg-gradient-to-br from-gray-300 to-gray-500 text-black'
  if (rank === 3) return 'bg-gradient-to-br from-orange-400 to-orange-600 text-white'
  return 'bg-white/20 text-white'
}

const calculateWinRate = (player) => {
  const totalMatches = (player.total_wins || 0) + (player.total_losses || 0)
  if (totalMatches === 0) return 0
  return Math.round((player.total_wins / totalMatches) * 100)
}

const fetchLeaderboards = async () => {
  loading.value = true
  try {
    // Fetch global leaderboard
    const globalResponse = await api.leaderboards.global(50)
    globalLeaderboard.value = globalResponse.data

    // Fetch friends leaderboard
    try {
      const friendsResponse = await api.leaderboards.friends(50)
      friendsLeaderboard.value = friendsResponse.data
    } catch (error) {
      console.log('Friends leaderboard not available:', error)
      friendsLeaderboard.value = []
    }
  } catch (error) {
    console.error('Failed to fetch leaderboards:', error)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  authStore.loadUserFromStorage()
  fetchLeaderboards()
})
</script>
