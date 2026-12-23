<template>
  <div class="hb-page max-w-6xl">
    <div>
      <h1 class="text-2xl sm:text-4xl font-extrabold text-ink">History &amp; Analytics</h1>
      <p class="text-xs sm:text-lg text-ink-muted mt-0.5">Track your ELO rating, category strengths, and review past questions.</p>
    </div>

    <!-- Top Analytics Cards (2x2 on phone, 4-col on desktop) -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4">
      <div class="hb-card p-4 sm:p-5">
        <p class="text-[11px] sm:text-xs font-extrabold uppercase text-ink-muted">ELO Rating</p>
        <p class="text-2xl sm:text-3xl font-extrabold text-grape mt-1">{{ analytics.elo_rating }}</p>
        <span class="inline-block mt-1 px-2.5 py-0.5 rounded-full bg-lemon text-ink text-[11px] font-extrabold">
          {{ analytics.elo_tier }} Tier
        </span>
      </div>
      <div class="hb-card p-4 sm:p-5">
        <p class="text-[11px] sm:text-xs font-extrabold uppercase text-ink-muted">Accuracy</p>
        <p class="text-2xl sm:text-3xl font-extrabold text-mint-dark mt-1">{{ analytics.overall_accuracy }}%</p>
        <p class="text-xs font-semibold text-ink-muted mt-1">{{ analytics.total_matches }} matches</p>
      </div>
      <div class="hb-card p-4 sm:p-5">
        <p class="text-[11px] sm:text-xs font-extrabold uppercase text-ink-muted">Avg Speed</p>
        <p class="text-2xl sm:text-3xl font-extrabold text-sky-dark mt-1">
          {{ analytics.avg_response_ms > 0 ? `${(analytics.avg_response_ms / 1000).toFixed(1)}s` : '--' }}
        </p>
        <p class="text-xs font-semibold text-ink-muted mt-1">Per question</p>
      </div>
      <div class="hb-card p-4 sm:p-5">
        <p class="text-[11px] sm:text-xs font-extrabold uppercase text-ink-muted">Categories</p>
        <p class="text-2xl sm:text-3xl font-extrabold text-ink mt-1">{{ analytics.categories.length }}</p>
        <p class="text-xs font-semibold text-ink-muted mt-1">Topics played</p>
      </div>
    </div>

    <!-- Category Mastery -->
    <div v-if="analytics.categories.length > 0" class="hb-card p-4 sm:p-6">
      <h2 class="text-lg sm:text-2xl font-extrabold text-ink mb-3 sm:mb-4 flex items-center gap-2">
        <Brain class="w-5 h-5 sm:w-6 sm:h-6 text-grape" :stroke-width="2.4" />
        <span>Category Mastery</span>
      </h2>
      <div class="grid grid-cols-1 md:grid-cols-2 gap-3 sm:gap-4">
        <div
          v-for="cat in analytics.categories"
          :key="cat.category"
          class="p-3.5 sm:p-4 rounded-2xl bg-lavender-soft border border-lavender-border"
        >
          <div class="flex items-center justify-between gap-2 mb-2">
            <span class="font-extrabold text-sm sm:text-base text-ink truncate">{{ cat.category }}</span>
            <span class="text-[11px] sm:text-xs font-bold text-ink-muted shrink-0">{{ cat.matches_played }}m • {{ cat.win_rate }}% WR</span>
          </div>
          <div class="w-full h-2.5 sm:h-3 bg-white rounded-full overflow-hidden mb-2 border border-lavender-border">
            <div class="h-full bg-mint rounded-full" :style="{ width: `${cat.accuracy}%` }"></div>
          </div>
          <div class="flex justify-between text-xs font-bold text-ink-muted">
            <span>Accuracy: <strong class="text-mint-dark">{{ cat.accuracy }}%</strong></span>
            <span>Avg Score: <strong class="text-grape">{{ cat.avg_score }}</strong></span>
          </div>
        </div>
      </div>
    </div>

    <!-- Recent Matches -->
    <div class="hb-card p-4 sm:p-6">
      <h2 class="text-lg sm:text-2xl font-extrabold text-ink mb-3 sm:mb-4">Recent Matches</h2>

      <div v-if="loading" class="text-center py-10 text-ink-muted font-bold">Loading match history...</div>

      <div v-else-if="matches.length === 0" class="text-center py-10 text-ink-muted font-bold text-sm sm:text-base">
        No completed matches yet. Play a round to see your breakdown here!
      </div>

      <div v-else class="space-y-2.5 sm:space-y-3">
        <router-link
          v-for="match in matches"
          :key="match.match_id"
          :to="`/history/${match.match_id}`"
          class="block p-3.5 sm:p-4 rounded-2xl bg-lavender-soft hover:bg-lavender active:bg-lavender border border-lavender-border transition"
        >
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2.5 sm:gap-4">
            <div class="flex items-start sm:items-center gap-2.5 sm:gap-3 min-w-0">
              <span class="px-2.5 py-1 rounded-full text-[11px] font-extrabold uppercase shrink-0 mt-0.5 sm:mt-0" :class="outcomeBadge(match.outcome)">
                {{ match.outcome }}
              </span>
              <div class="min-w-0">
                <h3 class="font-extrabold text-ink text-base sm:text-lg truncate">{{ match.quiz_title }}</h3>
                <p class="text-[11px] sm:text-xs font-semibold text-ink-muted truncate">
                  {{ match.category }} • {{ match.difficulty }} • {{ match.match_type.toUpperCase() }}
                  <span v-if="match.completed_at" class="hidden sm:inline"> • {{ formatDate(match.completed_at) }}</span>
                </p>
              </div>
            </div>

            <div class="flex items-center justify-between sm:justify-end gap-4 sm:gap-5 pt-2 sm:pt-0 border-t sm:border-t-0 border-lavender-border/80">
              <div class="flex items-center gap-4">
                <div v-if="match.elo_delta !== 0" class="text-left sm:text-right">
                  <p class="text-[10px] sm:text-[11px] font-bold uppercase text-ink-muted">ELO</p>
                  <p class="font-extrabold text-xs sm:text-sm" :class="match.elo_delta > 0 ? 'text-mint-dark' : 'text-buzzer-dark'">
                    {{ match.elo_delta > 0 ? '+' : '' }}{{ match.elo_delta }}
                  </p>
                </div>
                <div class="text-left sm:text-right">
                  <p class="text-[10px] sm:text-[11px] font-bold uppercase text-ink-muted">Score</p>
                  <p class="text-lg sm:text-xl font-extrabold text-ink">{{ match.score }}</p>
                </div>
              </div>
              <span class="inline-flex items-center gap-1 text-xs sm:text-sm text-grape font-extrabold shrink-0">
                <span>Review</span>
                <ArrowRight class="w-4 h-4" :stroke-width="2.5" />
              </span>
            </div>
          </div>
        </router-link>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { Brain, ArrowRight } from 'lucide-vue-next'
import api from '../services/api'

const loading = ref(false)
const matches = ref([])
const analytics = ref({
  total_matches: 0,
  overall_accuracy: 0,
  avg_response_ms: 0,
  elo_rating: 1000,
  elo_tier: 'Bronze',
  categories: [],
})

const outcomeBadge = (outcome) => {
  switch (outcome) {
    case 'win': return 'bg-mint text-ink'
    case 'loss': return 'bg-buzzer text-ink'
    case 'tie': return 'bg-lemon text-ink'
    default: return 'bg-sky text-ink'
  }
}

const formatDate = (iso) => {
  try {
    return new Date(iso).toLocaleString()
  } catch {
    return ''
  }
}

onMounted(async () => {
  loading.value = true
  try {
    const [histRes, anRes] = await Promise.all([
      api.matches.getHistory(30, 0),
      api.users.getAnalytics(),
    ])
    matches.value = histRes.data || []
    if (anRes.data) {
      analytics.value = anRes.data
    }
  } catch (err) {
    console.error('Failed to load match history:', err)
  } finally {
    loading.value = false
  }
})
</script>
