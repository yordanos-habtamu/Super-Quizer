<template>
  <div class="hb-page max-w-6xl">
    <div>
      <h1 class="text-2xl sm:text-4xl font-extrabold text-ink">Badges &amp; Streaks</h1>
      <p class="text-xs sm:text-lg text-ink-muted mt-0.5">Hit milestones to earn badges and bonus XP.</p>
    </div>

    <!-- Hero Cards (Progress full width on mobile, 2 streak cards side-by-side) -->
    <div class="grid grid-cols-2 md:grid-cols-3 gap-3 sm:gap-5">
      <div class="col-span-2 md:col-span-1 hb-card p-4 sm:p-6">
        <p class="text-[11px] sm:text-xs font-extrabold uppercase text-ink-muted mb-1">Unlocked Progress</p>
        <p class="text-3xl sm:text-4xl font-extrabold text-grape">{{ unlockedCount }} / {{ achievements.length }}</p>
        <div class="w-full h-3 bg-lavender rounded-full mt-3 overflow-hidden">
          <div class="h-full bg-grape rounded-full transition-all duration-500" :style="{ width: `${progressPercent}%` }"></div>
        </div>
      </div>

      <div class="p-4 sm:p-6 rounded-2xl sm:rounded-3xl bg-lemon text-ink shadow-[0_4px_0_#C99E10]">
        <p class="inline-flex items-center gap-1.5 text-[11px] sm:text-xs font-extrabold uppercase mb-1">
          <Flame class="w-3.5 h-3.5" :stroke-width="2.6" />
          <span>Win Streak</span>
        </p>
        <p class="text-3xl sm:text-4xl font-extrabold">{{ streak.current_win_streak }}</p>
        <p class="text-xs sm:text-sm font-bold mt-1 opacity-80">Best: {{ streak.longest_win_streak }} wins</p>
      </div>

      <div class="p-4 sm:p-6 rounded-2xl sm:rounded-3xl bg-mint text-ink shadow-[0_4px_0_#199F75]">
        <p class="inline-flex items-center gap-1.5 text-[11px] sm:text-xs font-extrabold uppercase mb-1">
          <Calendar class="w-3.5 h-3.5" :stroke-width="2.6" />
          <span>Daily Login</span>
        </p>
        <p class="text-3xl sm:text-4xl font-extrabold">{{ streak.daily_login_streak }}</p>
        <p class="text-xs sm:text-sm font-bold mt-1 opacity-80">
          {{ streak.daily_login_streak === 1 ? '1 day' : `${streak.daily_login_streak} days` }}
        </p>
      </div>
    </div>

    <div v-if="loading" class="text-center py-12 text-ink-muted font-bold text-lg">
      Loading badges...
    </div>

    <div v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3.5 sm:gap-5">
      <div
        v-for="ach in achievements"
        :key="ach.id"
        class="rounded-2xl sm:rounded-3xl p-4 sm:p-6 border-2 transition"
        :class="ach.unlocked
          ? 'bg-white border-lemon shadow-[0_4px_0_#C99E10]'
          : 'bg-lavender-soft border-lavender-border opacity-75'"
      >
        <div class="flex items-start justify-between gap-3 mb-3">
          <div
            class="w-12 h-12 rounded-2xl flex items-center justify-center shrink-0"
            :class="ach.unlocked ? 'bg-lemon text-ink' : 'bg-lavender text-ink-muted'"
          >
            <AchievementIcon :name="ach.name" :icon="ach.icon" size-class="w-6 h-6" />
          </div>
          <span
            class="inline-flex items-center gap-1 px-2.5 sm:px-3 py-1 rounded-full text-[11px] sm:text-xs font-extrabold"
            :class="ach.unlocked ? 'bg-mint text-ink' : 'bg-lavender text-ink-muted'"
          >
            <Check v-if="ach.unlocked" class="w-3.5 h-3.5" :stroke-width="3" />
            <span>{{ ach.unlocked ? 'UNLOCKED' : 'LOCKED' }}</span>
          </span>
        </div>

        <h3 class="text-lg sm:text-xl font-extrabold text-ink mb-1">{{ ach.name }}</h3>
        <p class="text-xs sm:text-sm text-ink-muted mb-3.5 sm:mb-4">{{ ach.description }}</p>

        <div class="flex items-center justify-between text-xs font-bold pt-2.5 sm:pt-3 border-t border-lavender-border">
          <span class="px-2.5 py-0.5 rounded-full bg-lemon-soft text-ink font-extrabold">+{{ ach.xp_reward }} XP</span>
          <span v-if="ach.unlocked && ach.unlocked_at" class="text-ink-muted">
            {{ formatDate(ach.unlocked_at) }}
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { Flame, Calendar, Check } from 'lucide-vue-next'
import api from '../services/api'
import AchievementIcon from '../components/AchievementIcon.vue'

const loading = ref(false)
const achievements = ref([])
const streak = ref({
  current_win_streak: 0,
  longest_win_streak: 0,
  daily_login_streak: 0,
})

const unlockedCount = computed(() => achievements.value.filter((a) => a.unlocked).length)
const progressPercent = computed(() => {
  if (achievements.value.length === 0) return 0
  return Math.round((unlockedCount.value / achievements.value.length) * 100)
})

const formatDate = (iso) => {
  try {
    return new Date(iso).toLocaleDateString()
  } catch {
    return ''
  }
}

onMounted(async () => {
  loading.value = true
  try {
    const [achRes, streakRes] = await Promise.all([
      api.achievements.getAll(),
      api.streaks.get(),
    ])
    achievements.value = achRes.data || []
    streak.value = streakRes.data || streak.value
  } catch (err) {
    console.error('Failed to load achievements:', err)
  } finally {
    loading.value = false
  }
})
</script>
