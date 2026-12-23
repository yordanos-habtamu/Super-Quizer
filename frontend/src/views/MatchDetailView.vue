<template>
  <div class="hb-page max-w-4xl">
    <div>
      <router-link to="/history" class="inline-flex items-center gap-1.5 text-sm font-bold text-grape hover:underline py-1">
        <ArrowLeft class="w-4 h-4" :stroke-width="2.4" />
        <span>Back to History</span>
      </router-link>
    </div>

    <div v-if="loading" class="text-center py-14 text-ink-muted font-bold text-lg">
      Loading match breakdown...
    </div>

    <div v-else-if="detail" class="space-y-5 sm:space-y-6">
      <div class="hb-card p-4 sm:p-6 space-y-4 sm:space-y-5">
        <div class="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-2">
          <div>
            <h1 class="text-2xl sm:text-3xl font-extrabold text-ink leading-tight">{{ detail.quiz_title }}</h1>
            <p class="text-xs sm:text-sm font-semibold text-ink-muted mt-1">
              {{ detail.category }} • {{ detail.difficulty?.toUpperCase() }} • {{ detail.match_type?.toUpperCase() }}
            </p>
          </div>
          <div class="flex items-center gap-2.5 shrink-0">
            <span v-if="detail.completed_at" class="text-xs font-bold text-ink-muted">
              {{ new Date(detail.completed_at).toLocaleString() }}
            </span>
            <button
              type="button"
              @click="shareModalOpen = true"
              class="hb-btn-grape !py-2 !px-3.5 !min-h-[38px] text-xs"
            >
              <Share2 class="w-3.5 h-3.5" :stroke-width="2.5" />
              <span>Create Post</span>
            </button>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5 sm:gap-3">
          <div
            v-for="p in detail.players"
            :key="p.user_id"
            class="p-3.5 sm:p-4 rounded-2xl flex items-center justify-between gap-2"
            :class="p.is_winner ? 'bg-lemon text-ink shadow-[0_3px_0_#C99E10]' : 'bg-lavender-soft text-ink'"
          >
            <div class="flex items-center gap-2.5 sm:gap-3 min-w-0">
              <UserAvatar :avatar="p.avatar" :username="p.username" size="sm" />
              <div class="min-w-0">
                <p class="font-extrabold text-sm sm:text-base truncate flex items-center gap-1.5">
                  <span class="truncate">{{ p.username }}</span>
                  <Trophy v-if="p.is_winner" class="w-4 h-4 text-grape shrink-0" :stroke-width="2.5" />
                </p>
                <p v-if="p.elo_delta !== 0" class="text-xs font-bold" :class="p.elo_delta > 0 ? 'text-mint-dark' : 'text-buzzer-dark'">
                  {{ p.elo_delta > 0 ? '+' : '' }}{{ p.elo_delta }} ELO
                </p>
              </div>
            </div>
            <p class="text-xl sm:text-2xl font-extrabold shrink-0">{{ p.score }}</p>
          </div>
        </div>
      </div>

      <!-- Question Review (matches Sheet 2 reveal states) -->
      <div class="space-y-3.5 sm:space-y-4">
        <h2 class="text-xl sm:text-2xl font-extrabold text-ink">Question Review</h2>

        <div v-for="q in detail.questions" :key="q.question_index" class="hb-card p-4 sm:p-6 space-y-3.5 sm:space-y-4">
          <div class="flex items-center justify-between gap-2">
            <span class="text-[11px] sm:text-xs font-extrabold uppercase px-2.5 sm:px-3 py-1 rounded-full bg-lavender text-grape">
              Q#{{ q.question_index + 1 }}
            </span>
            <div class="flex items-center gap-2 sm:gap-3 text-xs font-extrabold">
              <span v-if="q.time_ms > 0" class="inline-flex items-center gap-1 text-ink-muted">
                <Clock class="w-3.5 h-3.5" :stroke-width="2.4" />
                <span>{{ (q.time_ms / 1000).toFixed(1) }}s</span>
              </span>
              <span
                class="px-2.5 sm:px-3 py-1 rounded-full"
                :class="q.is_correct ? 'bg-mint text-ink' : 'bg-buzzer-soft text-buzzer-dark'"
              >
                {{ q.is_correct ? `Nailed it! +${q.points}` : (q.selected_index === undefined || q.selected_index === null ? 'Timed out' : 'Missed') }}
              </span>
            </div>
          </div>

          <p class="text-base sm:text-xl font-extrabold text-ink leading-snug">{{ q.text }}</p>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5 sm:gap-3">
            <div
              v-for="(opt, oIdx) in q.options"
              :key="oIdx"
              class="px-3.5 sm:px-4 py-3 rounded-2xl text-sm font-bold flex items-center justify-between gap-2"
              :class="optionReviewClass(q, oIdx)"
            >
              <span class="leading-snug">{{ opt }}</span>
              <span v-if="oIdx === q.correct_index" class="inline-flex items-center gap-1 text-xs font-extrabold shrink-0">
                <Check class="w-3.5 h-3.5" :stroke-width="3" />
                <span>Correct</span>
              </span>
              <span v-else-if="oIdx === q.selected_index" class="inline-flex items-center gap-1 text-xs font-extrabold text-buzzer-dark shrink-0">
                <X class="w-3.5 h-3.5" :stroke-width="3" />
                <span>Your pick</span>
              </span>
            </div>
          </div>

          <div v-if="q.explanation" class="p-3 sm:p-3.5 rounded-2xl bg-sky-soft border border-sky text-xs sm:text-sm text-ink font-medium flex items-start gap-2.5">
            <Lightbulb class="w-4 h-4 text-grape shrink-0 mt-0.5" :stroke-width="2.5" />
            <span><strong class="font-extrabold">Fun fact:</strong> {{ q.explanation }}</span>
          </div>
        </div>
      </div>
    </div>

    <SocialShareModal
      v-if="detail"
      :open="shareModalOpen"
      :match-id="detail.match_id || Number(route.params.id) || 0"
      :outcome="shareData.outcome"
      :username="authStore.user?.username || 'Player'"
      :quiz-title="detail.quiz_title || 'quibble Trivia'"
      :category="detail.category || ''"
      :score="shareData.score"
      :accuracy="shareData.accuracy"
      :correct-count="shareData.correctCount"
      :total-questions="shareData.totalQuestions"
      :xp-earned="0"
      :elo-delta="shareData.eloDelta"
      :opponent-name="shareData.opponentName"
      :opponent-score="shareData.opponentScore"
      @close="shareModalOpen = false"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft, Trophy, Clock, Check, X, Lightbulb, Share2 } from 'lucide-vue-next'
import api from '../services/api'
import { useAuthStore } from '../store/auth'
import { useNotificationStore } from '../store/notifications'
import UserAvatar from '../components/UserAvatar.vue'
import SocialShareModal from '../components/SocialShareModal.vue'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const notifications = useNotificationStore()

const loading = ref(false)
const detail = ref(null)
const shareModalOpen = ref(false)

const shareData = computed(() => {
  if (!detail.value) {
    return {
      outcome: 'win',
      score: 0,
      accuracy: 0,
      correctCount: 0,
      totalQuestions: 0,
      eloDelta: 0,
      opponentName: '',
      opponentScore: 0,
    }
  }
  const myId = authStore.user?.id
  const players = detail.value.players || []
  const me = players.find((p) => p.user_id === myId) || players[0] || {}
  const opp = players.find((p) => p.user_id !== me.user_id) || null
  const questions = detail.value.questions || []
  const correctCount = questions.filter((q) => q.is_correct).length
  const totalQuestions = questions.length
  const accuracy = totalQuestions > 0 ? Math.round((correctCount / totalQuestions) * 100) : 0

  let outcome = 'win'
  if (detail.value.match_type === 'solo') {
    outcome = 'solo'
  } else if (me.is_winner) {
    outcome = 'win'
  } else if (opp && me.score === opp.score) {
    outcome = 'tie'
  } else {
    outcome = 'loss'
  }

  return {
    outcome,
    score: me.score || 0,
    accuracy,
    correctCount,
    totalQuestions,
    eloDelta: me.elo_delta || 0,
    opponentName: opp?.username || '',
    opponentScore: opp?.score || 0,
  }
})

const optionReviewClass = (q, oIdx) => {
  if (oIdx === q.correct_index) {
    return 'bg-mint text-ink shadow-[0_3px_0_#199F75]'
  }
  if (oIdx === q.selected_index && !q.is_correct) {
    return 'bg-white text-ink border-2 border-dashed border-buzzer-dark'
  }
  return 'bg-lavender-soft text-ink-muted'
}

onMounted(async () => {
  loading.value = true
  try {
    const res = await api.matches.getDetail(route.params.id)
    detail.value = res.data
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Could not load match review')
    router.push('/history')
  } finally {
    loading.value = false
  }
})
</script>
