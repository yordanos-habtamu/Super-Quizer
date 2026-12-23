<template>
  <div class="min-h-[100dvh] bg-canvas flex items-center justify-center px-3.5 py-5 sm:p-4 pb-safe pt-safe">
    <div class="max-w-2xl w-full space-y-4 sm:space-y-5">
      <!-- Top Celebratory Banner -->
      <div
        class="rounded-3xl p-6 sm:p-8 text-center"
        :class="bannerClass"
      >
        <div class="w-16 h-16 sm:w-20 sm:h-20 mx-auto mb-3 rounded-3xl bg-white/25 flex items-center justify-center">
          <component :is="outcomeIcon" class="w-9 h-9 sm:w-11 sm:h-11" :stroke-width="2.4" />
        </div>
        <h1 class="text-3xl sm:text-5xl font-extrabold mb-1">{{ outcomeTitle }}</h1>
        <p class="text-sm sm:text-lg font-semibold opacity-90">{{ outcomeSubtitle }}</p>
      </div>

      <!-- Main Results Card -->
      <div class="hb-card p-5 sm:p-8 space-y-5 sm:space-y-6">
        <!-- Warm Encouragement Coach Card for Players Who Lost -->
        <div
          v-if="isLoss && encouragement"
          class="rounded-2xl bg-lavender-soft border-2 border-lavender-border p-4 sm:p-5 space-y-3"
        >
          <div class="flex items-start gap-3">
            <div class="w-10 h-10 rounded-2xl bg-grape text-lemon flex items-center justify-center shrink-0">
              <Sparkles class="w-5 h-5" :stroke-width="2.4" />
            </div>
            <div class="min-w-0 flex-1 space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <span class="px-2.5 py-0.5 rounded-full bg-mint text-ink text-[11px] font-extrabold uppercase tracking-wider">
                  {{ encouragement.badgeLabel }}
                </span>
                <span class="text-xs font-extrabold text-grape">Keep your head up</span>
              </div>
              <p class="text-sm sm:text-base font-bold text-ink leading-snug">
                {{ encouragement.message }}
              </p>
            </div>
          </div>

          <div class="flex flex-wrap items-center justify-between gap-2 pt-1 border-t border-lavender-border/80">
            <span class="inline-flex items-center gap-1.5 text-xs font-extrabold text-grape">
              <HeartHandshake class="w-4 h-4 shrink-0" :stroke-width="2.4" />
              <span>{{ encouragement.silverLining }}</span>
            </span>
            <router-link
              v-if="gameStore.dbMatchId"
              :to="`/history/${gameStore.dbMatchId}`"
              class="inline-flex items-center gap-1 text-xs font-extrabold text-grape hover:underline"
            >
              <BookOpen class="w-3.5 h-3.5" :stroke-width="2.5" />
              <span>Review answers</span>
            </router-link>
          </div>
        </div>

        <!-- Party / Group Podium (Sheet 2 Leaderboard Bar Style: #1 Lemon, #2+ Soft Lavender) -->
        <div v-if="isGroup && gameStore.standings.length > 0" class="space-y-2.5">
          <h2 class="text-lg sm:text-xl font-extrabold text-ink mb-2.5">Final Leaderboard</h2>
          <div
            v-for="entry in gameStore.standings"
            :key="entry.user_id"
            class="px-4 sm:px-5 py-3 sm:py-3.5 rounded-2xl flex items-center justify-between font-bold"
            :class="entry.position === 1 ? 'bg-lemon text-ink shadow-[0_3px_0_#C99E10]' : 'bg-lavender-soft text-ink'"
          >
            <div class="flex items-center gap-3 min-w-0">
              <span class="font-extrabold w-6 shrink-0">{{ entry.position }}</span>
              <span class="truncate">
                {{ entry.username }}
                <span v-if="entry.user_id === myUserId" class="text-xs text-grape font-extrabold ml-1">(You)</span>
              </span>
            </div>
            <span class="text-base sm:text-lg font-extrabold shrink-0 ml-2">{{ entry.score.toLocaleString() }}</span>
          </div>
        </div>

        <!-- Solo Score -->
        <div v-else-if="isSolo" class="p-5 sm:p-6 rounded-2xl bg-lemon text-ink text-center shadow-[0_4px_0_#C99E10]">
          <p class="text-xs font-extrabold uppercase tracking-wider mb-1">Final Score</p>
          <p class="text-4xl sm:text-5xl font-extrabold">{{ gameStore.yourScore.toLocaleString() }}</p>
        </div>

        <!-- 1v1 / Bot Scores -->
        <div v-else class="grid grid-cols-2 gap-3 sm:gap-4">
          <div
            class="p-4 sm:p-5 rounded-2xl text-center"
            :class="isWinner ? 'bg-lemon text-ink shadow-[0_4px_0_#C99E10]' : 'bg-lavender-soft text-ink'"
          >
            <p class="text-xs font-extrabold uppercase tracking-wider mb-1">You</p>
            <p class="text-3xl sm:text-4xl font-extrabold">{{ gameStore.yourScore.toLocaleString() }}</p>
          </div>
          <div
            class="p-4 sm:p-5 rounded-2xl text-center"
            :class="!isWinner && !isTie ? 'bg-lemon text-ink shadow-[0_4px_0_#C99E10]' : 'bg-lavender-soft text-ink'"
          >
            <p class="text-xs font-extrabold uppercase tracking-wider mb-1 truncate">{{ gameStore.opponentUsername }}</p>
            <p class="text-3xl sm:text-4xl font-extrabold">{{ gameStore.opponentScore.toLocaleString() }}</p>
          </div>
        </div>

        <!-- XP & ELO Pills -->
        <div class="grid gap-3" :class="gameStore.eloDelta !== 0 ? 'grid-cols-2' : 'grid-cols-1'">
          <div class="p-3.5 sm:p-4 rounded-2xl bg-mint text-ink text-center shadow-[0_4px_0_#199F75]">
            <p class="text-[11px] sm:text-xs font-extrabold uppercase">XP Earned</p>
            <p class="text-2xl sm:text-3xl font-extrabold mt-0.5">+{{ gameStore.xpEarned }} XP</p>
          </div>
          <div
            v-if="gameStore.eloDelta !== 0"
            class="p-3.5 sm:p-4 rounded-2xl text-center"
            :class="gameStore.eloDelta > 0
              ? 'bg-sky text-ink shadow-[0_4px_0_#1C8FC9]'
              : 'bg-lavender-soft text-ink'"
          >
            <p class="text-[11px] sm:text-xs font-extrabold uppercase">ELO Change</p>
            <p class="text-2xl sm:text-3xl font-extrabold mt-0.5">
              {{ gameStore.eloDelta > 0 ? '+' : '' }}{{ gameStore.eloDelta }}
            </p>
          </div>
        </div>

        <!-- Match Stats -->
        <div class="grid grid-cols-3 gap-2 sm:gap-3 text-center p-3.5 sm:p-4 rounded-2xl bg-lavender-soft">
          <div>
            <p class="text-[11px] sm:text-xs font-bold text-ink-muted uppercase">Duration</p>
            <p class="text-lg sm:text-xl font-extrabold text-ink mt-0.5">{{ formattedDuration }}</p>
          </div>
          <div>
            <p class="text-[11px] sm:text-xs font-bold text-ink-muted uppercase">Correct</p>
            <p class="text-lg sm:text-xl font-extrabold text-ink mt-0.5">{{ gameStore.correctCount }}/{{ gameStore.totalQuestions }}</p>
          </div>
          <div>
            <p class="text-[11px] sm:text-xs font-bold text-ink-muted uppercase">Accuracy</p>
            <p class="text-lg sm:text-xl font-extrabold text-grape mt-0.5">{{ gameStore.accuracy }}%</p>
          </div>
        </div>

        <!-- Opt-In Social Post Prompt (Instagram / Facebook) -->
        <div class="rounded-2xl bg-lavender-soft border border-lavender-border p-4 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
          <div class="flex items-center gap-3 min-w-0">
            <div class="w-10 h-10 rounded-2xl bg-buzzer text-ink flex items-center justify-center shrink-0 shadow-[0_3px_0_#C92B63]">
              <Share2 class="w-5 h-5" :stroke-width="2.4" />
            </div>
            <div class="min-w-0">
              <p class="font-extrabold text-sm sm:text-base text-ink leading-tight">
                {{ isLoss ? 'Share your comeback fuel?' : 'Share this match to Instagram or Facebook?' }}
              </p>
              <p class="text-xs text-ink-muted font-semibold mt-0.5">
                Preview the branded card and edit your caption first — only posted if you approve.
              </p>
            </div>
          </div>
          <button
            type="button"
            @click="shareModalOpen = true"
            class="hb-btn-grape !py-2.5 !px-4 text-xs sm:text-sm shrink-0 w-full sm:w-auto"
          >
            <Share2 class="w-4 h-4" :stroke-width="2.4" />
            <span>Create Post</span>
          </button>
        </div>

        <!-- Action Buttons -->
        <div class="flex flex-col sm:flex-row gap-2.5 sm:gap-3 pt-1">
          <button
            v-if="canRematch"
            @click="requestRematch"
            :disabled="rematchSent"
            class="w-full sm:flex-1 hb-btn-buzzer"
          >
            <Loader2 v-if="rematchSent" class="w-4 h-4 animate-spin" :stroke-width="2.5" />
            <Repeat v-else class="w-4 h-4" :stroke-width="2.5" />
            <span>{{ rematchSent ? 'Rematch sent...' : 'Rematch' }}</span>
          </button>
          <router-link
            v-else-if="isLoss && gameStore.dbMatchId"
            :to="`/history/${gameStore.dbMatchId}`"
            class="w-full sm:flex-1 hb-btn-sky"
          >
            <BookOpen class="w-4 h-4" :stroke-width="2.5" />
            <span>Review answers</span>
          </router-link>
          <button @click="playAgain" class="w-full sm:flex-1 hb-btn-lemon">
            <Target class="w-4 h-4" :stroke-width="2.5" />
            <span>Play again</span>
          </button>
          <button @click="goToDashboard" class="w-full sm:flex-1 hb-btn-outline">
            <Home class="w-4 h-4" :stroke-width="2.5" />
            <span>Home</span>
          </button>
        </div>
      </div>
    </div>

    <!-- Consent-Gated Instagram / Facebook Post Studio -->
    <SocialShareModal
      :open="shareModalOpen"
      :match-id="gameStore.dbMatchId || 0"
      :outcome="outcomeKey"
      :username="authStore.user?.username || 'Player'"
      :quiz-title="gameStore.quizTitle || 'quibble Trivia'"
      :category="gameStore.category || ''"
      :score="gameStore.yourScore"
      :accuracy="gameStore.accuracy"
      :correct-count="gameStore.correctCount"
      :total-questions="gameStore.totalQuestions"
      :xp-earned="gameStore.xpEarned"
      :elo-delta="gameStore.eloDelta"
      :opponent-name="isGroup ? '' : gameStore.opponentUsername"
      :opponent-score="gameStore.opponentScore"
      :encouragement="isLoss ? encouragement : null"
      @close="shareModalOpen = false"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import {
  Target,
  Trophy,
  Handshake,
  Flame,
  Repeat,
  Loader2,
  Home,
  Sparkles,
  HeartHandshake,
  Share2,
  BookOpen,
} from 'lucide-vue-next'
import sound from '../utils/sound'
import { getLossEncouragement } from '../utils/encouragement'
import { useGameStore } from '../store/game'
import { useAuthStore } from '../store/auth'
import SocialShareModal from '../components/SocialShareModal.vue'

const router = useRouter()
const gameStore = useGameStore()
const authStore = useAuthStore()

const rematchSent = ref(false)
const shareModalOpen = ref(false)
const myUserId = computed(() => gameStore.myUserId || authStore.user?.id)
const isSolo = computed(() => gameStore.matchType === 'solo')
const isGroup = computed(() => gameStore.matchType === 'group' || gameStore.matchType === 'club')
const canRematch = computed(() =>
  gameStore.matchType === '1v1' &&
  gameStore.opponentId &&
  gameStore.opponentId > 0 &&
  gameStore.quizId
)

const isWinner = computed(() => {
  if (isSolo.value) return true
  if (gameStore.winnerId && myUserId.value) {
    return gameStore.winnerId === myUserId.value
  }
  return gameStore.yourScore > gameStore.opponentScore
})

const isTie = computed(() => {
  if (isSolo.value || gameStore.forfeit) return false
  if (gameStore.winnerId === 0) return true
  return gameStore.yourScore === gameStore.opponentScore
})

const bannerClass = computed(() => {
  if (isSolo.value) return 'bg-mint text-ink shadow-[0_6px_0_#199F75]'
  if (isWinner.value) return 'bg-lemon text-ink shadow-[0_6px_0_#C99E10]'
  if (isTie.value) return 'bg-sky text-ink shadow-[0_6px_0_#1C8FC9]'
  return 'bg-grape text-white shadow-[0_6px_0_#261162]'
})

const outcomeIcon = computed(() => {
  if (isSolo.value) return Target
  if (isWinner.value) return Trophy
  if (isTie.value) return Handshake
  return Flame
})

const isLoss = computed(() => !isSolo.value && !isWinner.value && !isTie.value)

const outcomeKey = computed(() => {
  if (isSolo.value) return 'solo'
  if (isWinner.value) return 'win'
  if (isTie.value) return 'tie'
  return 'loss'
})

const encouragement = computed(() => {
  if (!isLoss.value) return null
  return getLossEncouragement({
    matchType: gameStore.matchType,
    yourScore: gameStore.yourScore,
    opponentScore: gameStore.opponentScore,
    accuracy: gameStore.accuracy,
    correctCount: gameStore.correctCount,
    totalQuestions: gameStore.totalQuestions,
    xpEarned: gameStore.xpEarned,
    standings: gameStore.standings,
    myUserId: myUserId.value,
    opponentUsername: gameStore.opponentUsername,
  })
})

const outcomeTitle = computed(() => {
  if (isSolo.value) return 'Practice complete!'
  if (isWinner.value) return 'You nailed it!'
  if (isTie.value) return 'Dead heat!'
  return encouragement.value?.title || 'So close!'
})

const outcomeSubtitle = computed(() => {
  if (isSolo.value) return 'Warm-up done — ready to challenge your crew?'
  if (isWinner.value) return gameStore.forfeit ? 'Your opponent left — victory by forfeit!' : 'Take a bow, trivia champ.'
  if (isTie.value) return 'Great minds think alike.'
  return encouragement.value?.subtitle || 'Run it back and take the next one!'
})

const formattedDuration = computed(() => {
  const secs = Math.max(0, gameStore.durationSeconds || 0)
  const mins = Math.floor(secs / 60)
  const rem = secs % 60
  return `${mins}:${String(rem).padStart(2, '0')}`
})

const requestRematch = () => {
  if (!canRematch.value) return
  rematchSent.value = true
  gameStore.sendChallenge(gameStore.opponentId, gameStore.quizId, true)
}

const playAgain = () => {
  const prevQuizId = gameStore.quizId
  const prevType = gameStore.matchType
  gameStore.resetGame()
  if (prevType === 'solo' && prevQuizId) {
    gameStore.startSolo(prevQuizId)
  } else if (prevType === 'bot' && prevQuizId) {
    gameStore.startBotMatch(prevQuizId)
  } else {
    router.push('/quizzes')
  }
}

const goToDashboard = () => {
  gameStore.resetGame()
  router.push('/dashboard')
}

onMounted(async () => {
  authStore.loadUserFromStorage()
  if (!gameStore.matchId) {
    router.push('/dashboard')
    return
  }
  if (isWinner.value) {
    sound.playVictory()
  }
  await authStore.refreshUser()
})
</script>
