<template>
  <div class="hb-page max-w-6xl">
    <!-- Grape Hero Welcome Banner -->
    <div class="bg-grape rounded-3xl p-5 sm:p-8 text-white shadow-[0_6px_0_#261162] flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4 sm:gap-6">
      <div class="min-w-0">
        <div class="flex items-center justify-between gap-2 mb-2.5">
          <span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-white/15 text-lemon text-xs font-extrabold uppercase tracking-wider">
            <Zap class="w-3.5 h-3.5" :stroke-width="2.5" />
            <span>Level {{ authStore.user?.level || 1 }} • {{ authStore.user?.rank || 'Beginner' }}</span>
          </span>
          <button
            @click="refreshStats"
            :disabled="loading"
            class="lg:hidden p-2 rounded-xl bg-white/15 active:bg-white/25 text-white"
            aria-label="Refresh stats"
          >
            <RefreshCw class="w-4 h-4" :class="{ 'animate-spin': loading }" :stroke-width="2.4" />
          </button>
        </div>
        <h1 class="text-2xl sm:text-4xl font-extrabold tracking-tight leading-snug">
          Hey {{ authStore.user?.username || 'Player' }}, ready for trivia night?
        </h1>
        <p class="text-white/80 mt-1 text-sm sm:text-base font-medium">
          Trivia night, wherever your people are.
        </p>
      </div>

      <div class="grid grid-cols-2 sm:flex sm:flex-wrap gap-2.5 sm:gap-3 shrink-0">
        <router-link to="/quizzes" class="hb-btn-buzzer text-sm sm:text-base">
          <Target class="w-4 h-4 sm:w-5 sm:h-5" :stroke-width="2.5" />
          <span>Start game</span>
        </router-link>
        <router-link to="/lobby" class="hb-btn-lemon text-sm sm:text-base">
          <PartyPopper class="w-4 h-4 sm:w-5 sm:h-5" :stroke-width="2.5" />
          <span>Host party</span>
        </router-link>
        <button
          @click="refreshStats"
          :disabled="loading"
          class="hidden lg:inline-flex hb-btn bg-white/15 hover:bg-white/25 text-white border border-white/25 text-sm"
        >
          <RefreshCw class="w-4 h-4" :class="{ 'animate-spin': loading }" :stroke-width="2.4" />
          <span>Refresh</span>
        </button>
      </div>
    </div>

    <!-- XP & Level Progress Card -->
    <div class="hb-card p-4 sm:p-7">
      <div class="grid grid-cols-3 gap-2.5 sm:gap-4 mb-5">
        <div class="p-3 sm:p-4 rounded-2xl bg-lemon-soft border border-lemon/50 text-center">
          <p class="text-[10px] sm:text-xs font-extrabold uppercase tracking-wider text-ink-muted">Total XP</p>
          <p class="text-lg sm:text-3xl font-extrabold text-ink mt-1 truncate">
            {{ (authStore.user?.total_xp ?? authStore.user?.xp ?? 0).toLocaleString() }}
          </p>
        </div>
        <div class="p-3 sm:p-4 rounded-2xl bg-mint-soft border border-mint/50 text-center">
          <p class="text-[10px] sm:text-xs font-extrabold uppercase tracking-wider text-ink-muted">ELO</p>
          <p class="text-lg sm:text-3xl font-extrabold text-ink mt-1">
            {{ authStore.user?.elo_rating || 1000 }}
          </p>
          <p class="text-[10px] sm:text-xs font-bold text-grape leading-tight">
            {{ authStore.user?.elo_tier || 'Bronze' }}
          </p>
        </div>
        <div class="p-3 sm:p-4 rounded-2xl bg-sky-soft border border-sky/50 text-center">
          <p class="text-[10px] sm:text-xs font-extrabold uppercase tracking-wider text-ink-muted">Streak</p>
          <p class="text-lg sm:text-3xl font-extrabold text-ink mt-1">
            {{ stats.dailyStreak }}d
          </p>
          <p class="hidden sm:block text-xs font-bold text-ink-muted">daily login</p>
        </div>
      </div>

      <!-- Progress Bar -->
      <div>
        <div class="flex justify-between text-xs font-bold text-ink-muted mb-2">
          <span>Lvl {{ authStore.user?.level || 1 }} → Lvl {{ (authStore.user?.level || 1) + 1 }}</span>
          <span class="text-grape">{{ authStore.user?.xp || 0 }} / {{ nextLevelThreshold }} XP</span>
        </div>
        <div class="w-full h-3 bg-lavender rounded-full overflow-hidden">
          <div
            class="h-full bg-grape rounded-full transition-all duration-500"
            :style="{ width: `${xpProgressPercent}%` }"
          ></div>
        </div>
      </div>
    </div>

    <!-- Quick Action Strip -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-3 sm:gap-4">
      <router-link to="/quizzes/new" class="hb-card p-4 sm:p-5 hover:border-grape active:bg-lavender-soft transition flex items-center justify-between gap-3 group">
        <div class="flex items-start gap-3 min-w-0">
          <div class="w-10 h-10 rounded-xl bg-lemon-soft text-ink flex items-center justify-center shrink-0">
            <Sparkles class="w-5 h-5 text-grape" :stroke-width="2.4" />
          </div>
          <div class="min-w-0">
            <p class="text-base font-extrabold text-ink group-hover:text-grape transition">Build or AI-Generate Quiz</p>
            <p class="text-xs sm:text-sm text-ink-muted mt-0.5">Craft custom questions or spin up a deck</p>
          </div>
        </div>
        <ArrowRight class="w-5 h-5 text-ink-muted group-hover:text-grape shrink-0 transition" :stroke-width="2.4" />
      </router-link>

      <router-link to="/clubs" class="hb-card p-4 sm:p-5 hover:border-grape active:bg-lavender-soft transition flex items-center justify-between gap-3 group">
        <div class="flex items-start gap-3 min-w-0">
          <div class="w-10 h-10 rounded-xl bg-mint-soft text-ink flex items-center justify-center shrink-0">
            <Shield class="w-5 h-5 text-mint-dark" :stroke-width="2.4" />
          </div>
          <div class="min-w-0">
            <p class="text-base font-extrabold text-ink group-hover:text-grape transition">Join a Club</p>
            <p class="text-xs sm:text-sm text-ink-muted mt-0.5">Share private quizzes and climb club boards</p>
          </div>
        </div>
        <ArrowRight class="w-5 h-5 text-ink-muted group-hover:text-grape shrink-0 transition" :stroke-width="2.4" />
      </router-link>

      <router-link to="/history" class="hb-card p-4 sm:p-5 hover:border-grape active:bg-lavender-soft transition flex items-center justify-between gap-3 group">
        <div class="flex items-start gap-3 min-w-0">
          <div class="w-10 h-10 rounded-xl bg-sky-soft text-ink flex items-center justify-center shrink-0">
            <History class="w-5 h-5 text-sky-dark" :stroke-width="2.4" />
          </div>
          <div class="min-w-0">
            <p class="text-base font-extrabold text-ink group-hover:text-grape transition">Review Past Matches</p>
            <p class="text-xs sm:text-sm text-ink-muted mt-0.5">Check category mastery and breakdowns</p>
          </div>
        </div>
        <ArrowRight class="w-5 h-5 text-ink-muted group-hover:text-grape shrink-0 transition" :stroke-width="2.4" />
      </router-link>
    </div>

    <!-- Statistics (2x2 on phones, 4-col on desktop) -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-5">
      <div class="hb-card p-4 sm:p-6">
        <p class="inline-flex items-center gap-1.5 text-[11px] sm:text-xs font-extrabold uppercase tracking-wider text-ink-muted mb-1.5">
          <Trophy class="w-3.5 h-3.5 text-grape" :stroke-width="2.4" />
          <span>Matches</span>
        </p>
        <p class="text-3xl sm:text-4xl font-extrabold text-ink">{{ stats.totalMatches }}</p>
        <p class="text-xs sm:text-sm text-ink-muted mt-1">{{ stats.wins }}W • {{ stats.losses }}L</p>
      </div>

      <div class="hb-card p-4 sm:p-6">
        <p class="inline-flex items-center gap-1.5 text-[11px] sm:text-xs font-extrabold uppercase tracking-wider text-ink-muted mb-1.5">
          <Sparkles class="w-3.5 h-3.5 text-mint-dark" :stroke-width="2.4" />
          <span>Win Rate</span>
        </p>
        <p class="text-3xl sm:text-4xl font-extrabold text-ink">{{ winRatePercent }}%</p>
        <p class="text-xs sm:text-sm text-ink-muted mt-1">{{ stats.wins }} / {{ stats.totalMatches }}</p>
      </div>

      <div class="hb-card p-4 sm:p-6">
        <p class="inline-flex items-center gap-1.5 text-[11px] sm:text-xs font-extrabold uppercase tracking-wider text-ink-muted mb-1.5">
          <Flame class="w-3.5 h-3.5 text-buzzer-dark" :stroke-width="2.4" />
          <span>Win Streak</span>
        </p>
        <p class="text-3xl sm:text-4xl font-extrabold text-buzzer-dark">{{ stats.currentStreak }}</p>
        <p class="text-xs sm:text-sm text-ink-muted mt-1">Best: {{ stats.bestStreak }}</p>
      </div>

      <router-link to="/achievements" class="hb-card p-4 sm:p-6 hover:border-lemon hover:bg-lemon-soft/40 active:bg-lemon-soft transition block">
        <p class="inline-flex items-center gap-1.5 text-[11px] sm:text-xs font-extrabold uppercase tracking-wider text-ink-muted mb-1.5">
          <Award class="w-3.5 h-3.5 text-grape" :stroke-width="2.4" />
          <span>Badges</span>
        </p>
        <p class="text-3xl sm:text-4xl font-extrabold text-grape">{{ stats.totalAchievements }}</p>
        <p class="text-xs sm:text-sm text-grape font-bold mt-1">View all →</p>
      </router-link>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import {
  Zap,
  RefreshCw,
  Target,
  PartyPopper,
  Sparkles,
  Shield,
  History,
  Trophy,
  Flame,
  Award,
  ArrowRight,
} from 'lucide-vue-next'
import { useAuthStore } from '../store/auth'
import api from '../services/api'

const route = useRoute()
const authStore = useAuthStore()

const stats = ref({
  totalMatches: 0,
  wins: 0,
  losses: 0,
  currentStreak: 0,
  bestStreak: 0,
  dailyStreak: 0,
  totalAchievements: 0,
})

const loading = ref(false)

const winRatePercent = computed(() => {
  if (stats.value.totalMatches === 0) return 0
  return Math.round((stats.value.wins / stats.value.totalMatches) * 100)
})

const nextLevelThreshold = computed(() => {
  return authStore.user?.xp_to_next_level || (authStore.user?.level || 1) * 100
})

const xpProgressPercent = computed(() => {
  const xp = authStore.user?.xp || 0
  return Math.min(100, Math.round((xp / nextLevelThreshold.value) * 100))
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
      bestStreak: data.longest_streak || 0,
      dailyStreak: data.daily_login_streak || 0,
      totalAchievements: data.total_achievements || 0,
    }
  } catch (error) {
    console.error('Failed to fetch user stats:', error)
  } finally {
    loading.value = false
  }
}

const refreshStats = async () => {
  await Promise.all([authStore.refreshUser(), fetchUserStats()])
}

onMounted(async () => {
  authStore.loadUserFromStorage()
  await refreshStats()
})

watch(() => route.path, async (newPath) => {
  if (newPath === '/dashboard') {
    await refreshStats()
  }
})
</script>
