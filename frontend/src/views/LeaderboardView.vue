<template>
  <div class="hb-page max-w-4xl">
    <div>
      <h1 class="text-2xl sm:text-4xl font-extrabold text-ink">Leaderboard</h1>
      <p class="text-xs sm:text-lg text-ink-muted mt-0.5">See who’s running trivia night across global, seasonal, and friends boards.</p>
    </div>

    <!-- Tabs & Season Selector -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
      <div class="grid grid-cols-3 sm:flex gap-2">
        <button @click="activeTab = 'global'" :class="activeTab === 'global' ? 'hb-tab-active' : 'hb-tab-idle'" class="!px-2.5 sm:!px-5 text-xs sm:text-sm">
          <Globe class="w-4 h-4 shrink-0" :stroke-width="2.4" />
          <span>Global</span>
        </button>
        <button @click="switchToSeasonal" :class="activeTab === 'seasonal' ? 'hb-tab-active' : 'hb-tab-idle'" class="!px-2.5 sm:!px-5 text-xs sm:text-sm">
          <Calendar class="w-4 h-4 shrink-0" :stroke-width="2.4" />
          <span>Season</span>
        </button>
        <button @click="activeTab = 'friends'" :class="activeTab === 'friends' ? 'hb-tab-active' : 'hb-tab-idle'" class="!px-2.5 sm:!px-5 text-xs sm:text-sm">
          <Users class="w-4 h-4 shrink-0" :stroke-width="2.4" />
          <span>Friends</span>
        </button>
      </div>

      <select
        v-if="activeTab === 'seasonal' && seasons.length > 0"
        v-model="selectedSeason"
        @change="fetchSeasonalLeaderboard"
        class="hb-input sm:!w-auto !py-2 text-sm font-bold"
      >
        <option v-for="s in seasons" :key="s.id" :value="s.name">
          {{ s.name }} {{ s.is_active ? '(Active)' : '' }}
        </option>
      </select>
    </div>

    <!-- Your Position Banner -->
    <div v-if="!loading && userPosition > 0" class="rounded-2xl p-4 sm:p-5 bg-grape text-white shadow-[0_4px_0_#261162] flex items-center justify-between gap-3">
      <div class="flex items-center gap-3 min-w-0">
        <div class="w-11 h-11 rounded-2xl bg-white/15 text-lemon flex items-center justify-center shrink-0">
          <Target class="w-6 h-6" :stroke-width="2.4" />
        </div>
        <div class="min-w-0">
          <p class="text-[11px] sm:text-xs font-extrabold uppercase tracking-wider text-lemon">Your Position</p>
          <p class="text-lg sm:text-2xl font-extrabold">#{{ userPosition }} of {{ currentLeaderboard.length }}</p>
        </div>
      </div>
      <div class="text-right font-bold text-xs sm:text-sm shrink-0">
        <span v-if="userPosition === 1" class="inline-flex items-center gap-1 px-2.5 sm:px-3 py-1 rounded-full bg-lemon text-ink font-extrabold">
          <Crown class="w-3.5 h-3.5" :stroke-width="2.5" />
          <span>#1 Champ!</span>
        </span>
        <span v-else class="text-white/90">
          {{ userPosition - 1 }} ahead
        </span>
      </div>
    </div>

    <!-- Leaderboard Card (matches Sheet 2: #1 solid Lemon bar, #2+ soft lavender bars) -->
    <div class="hb-card p-3.5 sm:p-6">
      <div v-if="loading" class="text-center py-12 text-ink-muted font-bold text-lg">
        Loading leaderboard...
      </div>

      <div v-else-if="currentLeaderboard.length === 0" class="text-center py-10 px-4">
        <p class="text-xl sm:text-2xl font-extrabold text-ink">No scores on this board yet</p>
        <p class="text-sm text-ink-muted mt-1">
          {{ activeTab === 'friends' ? 'Add some friends to see how you stack up!' : 'Play a match to claim #1!' }}
        </p>
      </div>

      <div v-else class="space-y-2.5 sm:space-y-3">
        <div
          v-for="(player, index) in currentLeaderboard"
          :key="player.user_id"
          class="rounded-2xl px-3.5 sm:px-5 py-3 sm:py-3.5 flex items-center justify-between gap-3 transition"
          :class="rowClass(index, player.user_id === authStore.user?.id)"
        >
          <div class="flex items-center gap-2.5 sm:gap-3.5 min-w-0">
            <span class="w-6 sm:w-7 text-center font-extrabold text-base sm:text-lg text-ink shrink-0">
              {{ index + 1 }}
            </span>

            <router-link :to="`/users/${player.user_id}`" class="flex items-center gap-2.5 sm:gap-3 group min-w-0">
              <UserAvatar :avatar="player.avatar" :username="player.username" size="sm" />
              <div class="min-w-0">
                <h3 class="text-sm sm:text-base font-extrabold text-ink group-hover:text-grape transition flex items-center gap-1.5">
                  <span class="truncate">{{ player.username }}</span>
                  <span v-if="player.user_id === authStore.user?.id" class="text-[10px] sm:text-xs px-1.5 sm:px-2 py-0.5 rounded-full bg-grape text-white font-extrabold shrink-0">
                    You
                  </span>
                </h3>
                <p class="text-[11px] sm:text-xs font-semibold text-ink-muted truncate">
                  Lvl {{ player.level }}
                  <span v-if="player.elo_rating" class="font-extrabold text-grape">
                    • {{ player.elo_tier || 'Bronze' }} ({{ player.elo_rating }})
                  </span>
                </p>
              </div>
            </router-link>
          </div>

          <!-- Compact Score on Phone, Full Columns on Desktop -->
          <div class="flex items-center gap-4 sm:gap-5 text-right shrink-0">
            <div>
              <p class="text-[10px] sm:text-[11px] font-bold uppercase text-ink-muted">
                {{ activeTab === 'seasonal' ? 'Pts' : 'XP' }}
              </p>
              <p class="text-base sm:text-lg font-extrabold text-ink leading-tight">
                {{ player.xp?.toLocaleString() }}
              </p>
              <p class="sm:hidden text-[10px] font-bold text-ink-muted">
                {{ player.total_wins || 0 }}W • {{ calculateWinRate(player) }}%
              </p>
            </div>
            <div class="hidden sm:block">
              <p class="text-[11px] font-bold uppercase text-ink-muted">Wins</p>
              <p class="text-lg font-extrabold text-mint-dark">{{ player.total_wins || 0 }}</p>
            </div>
            <div class="hidden sm:block">
              <p class="text-[11px] font-bold uppercase text-ink-muted">Win Rate</p>
              <p class="text-lg font-extrabold text-ink">{{ calculateWinRate(player) }}%</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { Globe, Calendar, Users, Target, Crown } from 'lucide-vue-next'
import { useAuthStore } from '../store/auth'
import api from '../services/api'
import UserAvatar from '../components/UserAvatar.vue'

const authStore = useAuthStore()
const activeTab = ref('global')
const loading = ref(false)
const globalLeaderboard = ref([])
const friendsLeaderboard = ref([])
const seasonalLeaderboard = ref([])
const seasons = ref([])
const selectedSeason = ref('')

const currentLeaderboard = computed(() => {
  if (activeTab.value === 'seasonal') return seasonalLeaderboard.value
  if (activeTab.value === 'friends') return friendsLeaderboard.value
  return globalLeaderboard.value
})

const userPosition = computed(() => {
  const index = currentLeaderboard.value.findIndex((p) => p.user_id === authStore.user?.id)
  return index >= 0 ? index + 1 : 0
})

const rowClass = (index, isMe) => {
  if (index === 0) {
    return 'bg-lemon text-ink shadow-[0_3px_0_#C99E10]'
  }
  if (isMe) {
    return 'bg-white border-2 border-grape'
  }
  return 'bg-lavender-soft hover:bg-lavender'
}

const calculateWinRate = (player) => {
  const totalMatches = (player.total_wins || 0) + (player.total_losses || 0)
  if (totalMatches === 0) return 0
  return Math.round((player.total_wins / totalMatches) * 100)
}

const fetchSeasonalLeaderboard = async () => {
  try {
    const res = await api.leaderboards.seasonal(selectedSeason.value, 50)
    seasonalLeaderboard.value = res.data || []
  } catch {
    seasonalLeaderboard.value = []
  }
}

const switchToSeasonal = async () => {
  activeTab.value = 'seasonal'
  await fetchSeasonalLeaderboard()
}

const fetchLeaderboards = async () => {
  loading.value = true
  try {
    const [globalRes, friendsRes, seasonsRes] = await Promise.all([
      api.leaderboards.global(50),
      api.leaderboards.friends(50).catch(() => ({ data: [] })),
      api.leaderboards.seasons().catch(() => ({ data: [] })),
    ])
    globalLeaderboard.value = globalRes.data || []
    friendsLeaderboard.value = friendsRes.data || []
    seasons.value = seasonsRes.data || []
    if (seasons.value.length > 0 && !selectedSeason.value) {
      const active = seasons.value.find((s) => s.is_active) || seasons.value[0]
      selectedSeason.value = active.name
    }
    await fetchSeasonalLeaderboard()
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
