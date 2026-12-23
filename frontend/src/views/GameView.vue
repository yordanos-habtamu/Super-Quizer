<template>
  <div class="min-h-[100dvh] bg-canvas px-3.5 py-3 sm:p-6 pb-safe flex flex-col">
    <div class="max-w-4xl w-full mx-auto flex-1 flex flex-col gap-3 sm:gap-5">
      <!-- Top Bar -->
      <div class="flex items-center justify-between gap-2 pt-safe">
        <div class="flex items-center gap-2 min-w-0">
          <HubbubLogo size="sm" theme="light" icon-only class="sm:hidden" />
          <HubbubLogo size="sm" theme="light" class="hidden sm:inline-flex" />
          <span class="px-2.5 py-1 rounded-full bg-lavender text-grape text-[11px] sm:text-xs font-extrabold uppercase truncate">
            {{ modeLabel }}
          </span>
        </div>

        <div class="flex items-center gap-1.5 sm:gap-2 shrink-0">
          <button
            @click="toggleSound"
            class="hb-btn-muted !py-2 !px-3 !min-h-[40px] text-sm"
            :title="muted ? 'Unmute sound effects' : 'Mute sound effects'"
          >
            <VolumeX v-if="muted" class="w-4 h-4" :stroke-width="2.4" />
            <Volume2 v-else class="w-4 h-4" :stroke-width="2.4" />
            <span class="hidden sm:inline">{{ muted ? 'Muted' : 'Sound' }}</span>
          </button>
          <button @click="handleLeaveMatch" class="hb-btn-outline !py-2 !px-3.5 !min-h-[40px] text-xs sm:text-sm">
            Leave
          </button>
        </div>
      </div>

      <!-- Feedback / Emote / Forfeit Banners -->
      <div v-if="gameStore.recentEmote" class="text-center">
        <span class="inline-flex items-center gap-2 px-4 py-2 rounded-2xl bg-ink text-white font-bold text-xs sm:text-sm shadow-[0_4px_0_#0D071D]">
          <span>{{ gameStore.recentEmote.username }}</span>
          <component
            v-if="reactionIconFor(gameStore.recentEmote.emote)"
            :is="reactionIconFor(gameStore.recentEmote.emote)"
            class="w-4 h-4 text-lemon"
            :stroke-width="2.5"
          />
          <span class="text-lemon font-extrabold">{{ reactionLabelFor(gameStore.recentEmote.emote) }}</span>
        </span>
      </div>
      <div v-if="gameStore.forfeitMessage" class="p-3 sm:p-4 rounded-2xl bg-mint text-ink font-extrabold text-sm sm:text-base text-center shadow-[0_4px_0_#199F75]">
        {{ gameStore.forfeitMessage }}
      </div>
      <div v-if="gameStore.errorMessage" class="p-3 sm:p-4 rounded-2xl bg-buzzer text-ink font-extrabold text-sm sm:text-base text-center shadow-[0_4px_0_#C92B63]">
        {{ gameStore.errorMessage }}
      </div>

      <!-- Compact Timer & Scoreboard HUD -->
      <div class="grid grid-cols-1 md:grid-cols-12 gap-3 sm:gap-4">
        <!-- Timer & Round (matches Sheet 2 'Timer and round') -->
        <div class="md:col-span-5 hb-card p-3.5 sm:p-5 flex items-center gap-3.5 sm:gap-5">
          <div class="relative w-14 h-14 sm:w-20 sm:h-20 shrink-0">
            <svg class="transform -rotate-90 w-full h-full" viewBox="0 0 80 80">
              <circle
                cx="40"
                cy="40"
                r="33"
                stroke="#EBE8F7"
                stroke-width="8"
                fill="transparent"
              />
              <circle
                cx="40"
                cy="40"
                r="33"
                stroke="#FF4F8B"
                stroke-width="8"
                stroke-linecap="round"
                fill="transparent"
                :stroke-dasharray="circumference"
                :stroke-dashoffset="timerOffset"
                class="transition-all duration-1000"
              />
            </svg>
            <div class="absolute inset-0 flex items-center justify-center">
              <span class="text-lg sm:text-2xl font-extrabold text-ink">{{ gameStore.timeRemaining }}</span>
            </div>
          </div>

          <div class="flex-1 min-w-0">
            <div class="flex items-center justify-between gap-2 mb-1.5 sm:mb-2">
              <p class="text-xs sm:text-sm font-extrabold text-ink">
                Question {{ gameStore.questionNum || 1 }} of {{ gameStore.totalQuestions || '—' }}
              </p>
              <span v-if="gameStore.streak >= 3" class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-lemon text-ink text-[11px] font-extrabold shrink-0">
                <Flame class="w-3 h-3" :stroke-width="2.6" />
                <span>{{ gameStore.streak }}x</span>
              </span>
            </div>
            <div class="w-full h-2.5 sm:h-3 bg-lavender rounded-full overflow-hidden">
              <div
                class="h-full bg-grape rounded-full transition-all duration-300"
                :style="{ width: `${roundProgressPercent}%` }"
              ></div>
            </div>
            <p v-if="gameStore.streak >= 3" class="hidden sm:inline-flex items-center gap-1 mt-2 px-2.5 py-0.5 rounded-full bg-lemon text-ink text-xs font-extrabold">
              <Flame class="w-3.5 h-3.5" :stroke-width="2.5" />
              <span>{{ gameStore.streak }} in a row. You’re on fire!</span>
            </p>
          </div>
        </div>

        <!-- Scoreboard -->
        <div class="md:col-span-7 hb-card p-3 sm:p-5 flex items-center">
          <!-- Solo -->
          <div v-if="isSolo" class="w-full flex items-center justify-between px-1 sm:px-2">
            <div>
              <p class="text-[11px] sm:text-xs font-extrabold uppercase text-ink-muted">Your Score</p>
              <p class="text-2xl sm:text-4xl font-extrabold text-grape">{{ gameStore.yourScore.toLocaleString() }}</p>
            </div>
            <span class="px-3 sm:px-4 py-1.5 sm:py-2 rounded-2xl bg-mint-soft text-ink font-extrabold text-xs sm:text-sm">
              Solo Practice
            </span>
          </div>

          <!-- Group / Party -->
          <div v-else-if="isGroup" class="w-full">
            <p class="text-[11px] sm:text-xs font-extrabold uppercase text-ink-muted mb-1.5 sm:mb-2">Live Standings</p>
            <div class="flex sm:grid sm:grid-cols-3 gap-2 overflow-x-auto no-scrollbar pb-0.5">
              <div
                v-for="p in gameStore.standings.slice(0, 6)"
                :key="p.user_id"
                class="px-3 py-1.5 sm:py-2 rounded-xl flex items-center justify-between text-xs sm:text-sm font-bold shrink-0 min-w-[125px] sm:min-w-0"
                :class="p.position === 1 ? 'bg-lemon text-ink' : 'bg-lavender-soft text-ink'"
              >
                <span class="truncate">{{ p.position }}. {{ p.username }}</span>
                <span class="font-extrabold ml-2">{{ p.score }}</span>
              </div>
            </div>
          </div>

          <!-- 1v1 / Bot -->
          <div v-else class="w-full grid grid-cols-2 gap-2.5 sm:gap-3">
            <div
              class="px-3 py-2.5 sm:p-3.5 rounded-2xl flex items-center justify-between gap-2"
              :class="gameStore.yourScore >= gameStore.opponentScore ? 'bg-lemon text-ink' : 'bg-lavender-soft text-ink'"
            >
              <span class="font-extrabold text-xs sm:text-sm">You</span>
              <span class="text-xl sm:text-2xl font-extrabold">{{ gameStore.yourScore }}</span>
            </div>
            <div
              class="px-3 py-2.5 sm:p-3.5 rounded-2xl flex items-center justify-between gap-2"
              :class="gameStore.opponentScore > gameStore.yourScore ? 'bg-lemon text-ink' : 'bg-lavender-soft text-ink'"
            >
              <span class="font-extrabold text-xs sm:text-sm truncate">{{ gameStore.opponentUsername }}</span>
              <span class="text-xl sm:text-2xl font-extrabold">{{ gameStore.opponentScore }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Question & 4-Color Tactile Answer Grid (exact match to Sheet 2) -->
      <div v-if="gameStore.currentQuestion" class="hb-card p-4 sm:p-8">
        <h2 class="text-xl sm:text-3xl font-extrabold text-ink leading-snug mb-5 sm:mb-7">
          {{ gameStore.currentQuestion.text }}
        </h2>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 sm:gap-4">
          <button
            v-for="(option, index) in gameStore.currentQuestion.options"
            :key="index"
            @click="submitAnswer(index)"
            :disabled="gameStore.answered"
            :class="getOptionClass(index)"
            class="w-full p-3.5 sm:p-4 min-h-[58px] sm:min-h-[68px] rounded-2xl font-bold text-base sm:text-lg transition-all duration-100 flex items-center gap-3 sm:gap-3.5 text-left disabled:cursor-not-allowed"
          >
            <!-- Crisp White Letter / Reveal Status Badge -->
            <span
              class="w-8 h-8 sm:w-9 sm:h-9 rounded-xl flex items-center justify-center font-extrabold text-sm shrink-0"
              :class="getBadgeClass(index)"
            >
              <Check v-if="getBadgeState(index) === 'correct'" class="w-4 h-4" :stroke-width="3" />
              <X v-else-if="getBadgeState(index) === 'wrong'" class="w-4 h-4" :stroke-width="3" />
              <span v-else-if="getBadgeState(index) === 'locked'" class="w-2.5 h-2.5 rounded-full bg-white"></span>
              <span v-else-if="getBadgeState(index) === 'idle-after'" class="w-2.5 h-0.5 rounded-full bg-ink-muted"></span>
              <span v-else>{{ LETTERS[index] || String(index + 1) }}</span>
            </span>
            <span class="flex-1 leading-snug">{{ option }}</span>
            <kbd
              v-if="!gameStore.answered"
              class="hidden md:inline-block px-2 py-0.5 text-xs rounded-lg bg-white/50 text-ink font-extrabold"
            >
              {{ index + 1 }}
            </kbd>
          </button>
        </div>
      </div>

      <!-- Waiting State -->
      <div v-else class="hb-card p-8 sm:p-10 text-center">
        <p class="text-xl sm:text-2xl font-extrabold text-ink">Get ready! Question coming up...</p>
      </div>

      <!-- Warm Quizmaster Feedback Banner (Sheet 1 & 2 voice) -->
      <div v-if="gameStore.lastAnswer && gameStore.currentQuestion" class="space-y-2.5 sm:space-y-3">
        <div
          v-if="gameStore.lastAnswer.correct"
          class="p-3.5 sm:p-5 rounded-2xl bg-mint text-ink font-extrabold text-base sm:text-lg flex items-center justify-between gap-2 shadow-[0_4px_0_#199F75]"
        >
          <span>Nailed it! +{{ gameStore.lastAnswer.pointsEarned }}</span>
          <span v-if="gameStore.streak >= 3" class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-lemon text-ink text-xs font-extrabold shrink-0">
            <Flame class="w-3.5 h-3.5" :stroke-width="2.5" />
            <span>{{ gameStore.streak }} in a row!</span>
          </span>
        </div>
        <div
          v-else
          class="p-3.5 sm:p-5 rounded-2xl bg-ink text-white font-bold text-base sm:text-lg shadow-[0_4px_0_#0D071D]"
        >
          So close. It was <span class="text-lemon font-extrabold">{{ gameStore.currentQuestion.options[gameStore.lastAnswer.correctAnswer] }}</span>.
        </div>

        <div
          v-if="gameStore.lastAnswer.explanation"
          class="p-3.5 sm:p-4 rounded-2xl bg-sky-soft border border-sky text-ink text-xs sm:text-sm font-medium flex items-start gap-2.5"
        >
          <Lightbulb class="w-4 h-4 text-grape shrink-0 mt-0.5" :stroke-width="2.5" />
          <span><strong class="font-extrabold">Fun fact:</strong> {{ gameStore.lastAnswer.explanation }}</span>
        </div>
      </div>

      <!-- Quick Reaction Bar (Multiplayer — vector icons, thumb friendly on phones) -->
      <div
        v-if="!isSolo && gameStore.gameStatus === 'playing'"
        class="mt-auto pt-1 flex items-center justify-center gap-2 overflow-x-auto no-scrollbar pb-1"
      >
        <button
          v-for="r in quickReactions"
          :key="r.code"
          @click="gameStore.sendEmote(r.code)"
          :aria-label="r.label"
          :title="r.label"
          class="min-w-[46px] min-h-[44px] px-3 py-2 rounded-2xl bg-white hover:bg-lemon-soft border border-lavender-border text-xs font-extrabold text-ink shadow-[0_3px_0_#E1DCF2] active:translate-y-[1px] transition shrink-0 inline-flex items-center justify-center gap-1.5"
        >
          <component :is="r.icon" class="w-4 h-4 text-grape" :stroke-width="2.4" />
          <span class="hidden sm:inline">{{ r.label }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import {
  Volume2,
  VolumeX,
  Flame,
  Lightbulb,
  Check,
  X,
  ThumbsUp,
  Zap,
  Smile,
  Brain,
  Trophy,
} from 'lucide-vue-next'
import api from '../services/api'
import sound from '../utils/sound'
import { useGameStore } from '../store/game'
import { useAuthStore } from '../store/auth'
import HubbubLogo from '../components/HubbubLogo.vue'

const router = useRouter()
const route = useRoute()
const gameStore = useGameStore()
const authStore = useAuthStore()

const muted = ref(sound.muted)
const quickReactions = [
  { code: 'NICE', label: 'Nice!', icon: ThumbsUp },
  { code: 'FIRE', label: 'On fire', icon: Flame },
  { code: 'FAST', label: 'Whoa', icon: Zap },
  { code: 'HAHA', label: 'Haha', icon: Smile },
  { code: 'SMART', label: 'Big brain', icon: Brain },
  { code: 'GG', label: 'GG', icon: Trophy },
]
const LETTERS = ['A', 'B', 'C', 'D', 'E', 'F']

const reactionIconFor = (code) => {
  const found = quickReactions.find((r) => r.code === code)
  return found ? found.icon : null
}

const reactionLabelFor = (code) => {
  const found = quickReactions.find((r) => r.code === code)
  return found ? found.label : code
}

// Exact hubbub 4-answer color sequence from Sheet 2: A=Buzzer, B=Sky, C=Lemon, D=Mint
const OPTION_STYLES = [
  'bg-buzzer text-ink shadow-[0_4px_0_#C92B63] hover:brightness-105 active:translate-y-[2px]',
  'bg-sky text-ink shadow-[0_4px_0_#1C8FC9] hover:brightness-105 active:translate-y-[2px]',
  'bg-lemon text-ink shadow-[0_4px_0_#C99E10] hover:brightness-105 active:translate-y-[2px]',
  'bg-mint text-ink shadow-[0_4px_0_#199F75] hover:brightness-105 active:translate-y-[2px]',
]

const circumference = 2 * Math.PI * 33
const isSolo = computed(() => gameStore.matchType === 'solo')
const isGroup = computed(() => gameStore.matchType === 'group' || gameStore.matchType === 'club')

const modeLabel = computed(() => {
  switch (gameStore.matchType) {
    case 'solo': return 'Solo Practice'
    case 'bot': return 'VS QuizBot'
    case 'group': return 'Party Match'
    case 'club': return 'Club Match'
    default: return '1v1 Match'
  }
})

const timerOffset = computed(() => {
  const limit = gameStore.timeLimit || 15
  const progress = Math.max(0, Math.min(1, gameStore.timeRemaining / limit))
  return circumference * (1 - progress)
})

const roundProgressPercent = computed(() => {
  if (!gameStore.totalQuestions) return 0
  return Math.min(100, Math.round((gameStore.questionNum / gameStore.totalQuestions) * 100))
})

const toggleSound = () => {
  muted.value = sound.toggleMute()
}

const handleKeydown = (e) => {
  if (gameStore.answered || !gameStore.currentQuestion) return
  const num = parseInt(e.key, 10)
  if (!Number.isNaN(num) && num >= 1 && num <= gameStore.currentQuestion.options.length) {
    submitAnswer(num - 1)
  }
}

onMounted(async () => {
  window.addEventListener('keydown', handleKeydown)
  authStore.loadUserFromStorage()
  gameStore.initializeWebSocket()

  if (!gameStore.matchId || !gameStore.currentQuestion) {
    const paramMatchId = String(route.params.matchId || '')
    try {
      const res = await api.matches.getActive()
      if (res.data?.active && res.data?.match_id) {
        gameStore.rejoinMatch(res.data.match_id)
        return
      }
    } catch {
      // ignore
    }
    if (!gameStore.matchId && paramMatchId) {
      router.push('/quizzes')
    }
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown)
})

watch(() => gameStore.lastAnswer, (ans) => {
  if (!ans) return
  if (ans.correct) {
    sound.playCorrect()
  } else {
    sound.playWrong()
  }
})

watch(() => gameStore.timeRemaining, (rem) => {
  if (gameStore.gameStatus === 'playing' && !gameStore.answered && rem > 0 && rem <= 3) {
    sound.playTick()
  }
})

watch(() => gameStore.gameStatus, (newStatus) => {
  if (newStatus === 'completed' && gameStore.matchId) {
    router.push(`/results/${gameStore.matchId}`)
  }
})

const submitAnswer = (index) => {
  if (!gameStore.answered) {
    gameStore.submitAnswer(index)
  }
}

const handleLeaveMatch = () => {
  const msg = isSolo.value
    ? 'End your solo practice session?'
    : 'Leave this match? Leaving early may count as a forfeit.'
  if (confirm(msg)) {
    gameStore.leaveMatch()
    router.push('/dashboard')
  }
}

// Exact 4 reveal states from Sheet 2: Correct (Mint), Your pick wrong (dashed Buzzer), Locked in (Ink border), Not picked (Lavender)
const getOptionClass = (index) => {
  if (!gameStore.answered) {
    return OPTION_STYLES[index % OPTION_STYLES.length]
  }

  if (gameStore.lastAnswer) {
    if (index === gameStore.lastAnswer.correctAnswer) {
      return 'bg-mint text-ink shadow-[0_4px_0_#199F75]'
    }
    if (index === gameStore.selectedOption && !gameStore.lastAnswer.correct) {
      return 'bg-white text-ink border-2 border-dashed border-buzzer-dark shadow-[0_4px_0_#C92B63]'
    }
    return 'bg-lavender text-ink-muted opacity-80'
  }

  // Locked in (waiting for server answer_result)
  if (index === gameStore.selectedOption) {
    return 'bg-white text-ink border-2 border-ink shadow-[0_4px_0_#1E1240]'
  }
  return 'bg-lavender text-ink-muted opacity-75'
}

const getBadgeClass = (index) => {
  if (!gameStore.answered) return 'bg-white text-ink'
  if (gameStore.lastAnswer) {
    if (index === gameStore.lastAnswer.correctAnswer) return 'bg-white text-mint-dark'
    if (index === gameStore.selectedOption && !gameStore.lastAnswer.correct) return 'bg-buzzer-soft text-buzzer-dark'
    return 'bg-white/70 text-ink-muted'
  }
  if (index === gameStore.selectedOption) return 'bg-ink text-white'
  return 'bg-white/70 text-ink-muted'
}

const getBadgeState = (index) => {
  if (!gameStore.answered) return 'letter'
  if (gameStore.lastAnswer) {
    if (index === gameStore.lastAnswer.correctAnswer) return 'correct'
    if (index === gameStore.selectedOption && !gameStore.lastAnswer.correct) return 'wrong'
    return 'idle-after'
  }
  if (index === gameStore.selectedOption) return 'locked'
  return 'idle-after'
}
</script>
