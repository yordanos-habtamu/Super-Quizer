<template>
  <div class="hb-page max-w-4xl">
    <!-- Active Party Lobby -->
    <div v-if="lobby" class="space-y-5 sm:space-y-6">
      <div class="bg-grape rounded-3xl p-5 sm:p-8 text-white shadow-[0_6px_0_#261162] space-y-4">
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0">
            <p class="text-[11px] sm:text-xs font-extrabold uppercase tracking-wider text-lemon mb-1">
              Grab a seat • Party Room
            </p>
            <h1 class="text-2xl sm:text-4xl font-extrabold leading-tight break-words">{{ lobby.quiz_title }}</h1>
          </div>
          <button @click="handleLeave" class="hb-btn-outline !py-2 !px-3.5 text-xs sm:text-sm shrink-0">
            Leave
          </button>
        </div>

        <div class="flex flex-col sm:flex-row sm:items-center gap-3 pt-1">
          <div class="flex items-center justify-between sm:justify-start gap-3 bg-white/10 rounded-2xl px-4 py-2.5">
            <span class="text-xs sm:text-sm font-semibold text-white/80">Room code</span>
            <code class="px-3.5 py-1 rounded-xl bg-white text-ink font-extrabold text-xl sm:text-2xl tracking-[0.22em] shadow-[0_3px_0_#261162]">
              {{ lobby.code }}
            </code>
          </div>
          <button @click="copyCode" class="w-full sm:w-auto hb-btn-lemon text-sm sm:text-base">
            <Copy class="w-4 h-4" :stroke-width="2.5" />
            <span>Invite friends</span>
          </button>
        </div>
      </div>

      <!-- Players Squircle Strip (matching quibble Component Library) -->
      <div class="hb-card p-5 sm:p-8">
        <div class="mb-5 sm:mb-6">
          <h2 class="text-lg sm:text-xl font-extrabold text-ink">
            Players ({{ lobby.players.length }} / {{ lobby.max_players }})
          </h2>
          <p class="text-xs sm:text-sm text-ink-muted mt-0.5">
            {{ lobby.players.length < 2 ? 'Waiting on at least 1 more player to start.' : 'Everyone’s in — ready when the host hits start!' }}
          </p>
        </div>

        <div class="grid grid-cols-3 sm:flex sm:flex-wrap gap-4 sm:gap-5 mb-6 sm:mb-8 justify-items-center">
          <div
            v-for="player in lobby.players"
            :key="player.user_id"
            class="flex flex-col items-center text-center w-full sm:w-20"
          >
            <UserAvatar :avatar="player.avatar" :username="player.username" size="lg" />
            <p class="text-xs sm:text-sm font-extrabold text-ink mt-2 truncate w-full">{{ player.username }}</p>
            <p
              class="text-[11px] sm:text-xs font-bold"
              :class="player.is_host ? 'text-grape' : player.ready ? 'text-mint-dark' : 'text-ink-muted'"
            >
              {{ player.is_host ? 'Host' : player.ready ? 'Ready' : 'Joining' }}
            </p>
          </div>

          <!-- Open Invite Slot -->
          <button
            v-if="lobby.players.length < lobby.max_players"
            @click="copyCode"
            class="flex flex-col items-center text-center w-full sm:w-20 group"
          >
            <div class="w-14 h-14 rounded-2xl bg-lavender group-hover:bg-lavender-border flex items-center justify-center text-ink-muted transition">
              <Plus class="w-6 h-6" :stroke-width="2.6" />
            </div>
            <p class="text-xs sm:text-sm font-extrabold text-ink-muted mt-2">Open</p>
            <p class="text-[11px] sm:text-xs font-bold text-ink-subtle">Invite</p>
          </button>
        </div>

        <!-- Tactile Lobby Action Bar -->
        <div class="flex flex-col sm:flex-row gap-2.5 sm:gap-3 sm:justify-end pt-4 border-t border-lavender-border">
          <button
            v-if="!isHost"
            @click="toggleReady"
            class="w-full sm:w-auto"
            :class="myReady ? 'hb-btn-mint' : 'hb-btn-lemon'"
          >
            <Check v-if="myReady" class="w-4 h-4" :stroke-width="2.8" />
            <span>{{ myReady ? 'Ready!' : 'Ready up' }}</span>
          </button>

          <button
            v-if="!isHost"
            disabled
            class="w-full sm:w-auto hb-btn-muted"
          >
            Waiting for host
          </button>

          <button
            v-if="isHost"
            @click="gameStore.startLobby()"
            :disabled="lobby.players.length < 2"
            class="w-full sm:w-auto hb-btn-buzzer text-base sm:text-lg px-8"
          >
            Start game
          </button>
        </div>
      </div>
    </div>

    <!-- Join / Host Party Cards (matching Sheet 2 'Join a room') -->
    <div v-else class="space-y-5 sm:space-y-6">
      <div>
        <h1 class="text-2xl sm:text-4xl font-extrabold text-ink mb-1">Party Rooms</h1>
        <p class="text-sm sm:text-lg text-ink-muted">Grab a seat with 2–20 friends in a private trivia night.</p>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 gap-4 sm:gap-6">
        <!-- Join a room -->
        <div class="hb-card p-5 sm:p-7 space-y-4">
          <h2 class="text-xl sm:text-2xl font-extrabold text-ink">Join a room</h2>
          <div>
            <label class="block text-sm font-bold text-ink-muted mb-1.5">Room code</label>
            <input
              v-model="joinCode"
              type="text"
              maxlength="10"
              placeholder="Q Z 7 K"
              autocapitalize="characters"
              class="hb-input text-center !text-2xl font-extrabold tracking-[0.25em] uppercase"
              @keyup.enter="handleJoin"
            />
          </div>
          <button
            @click="handleJoin"
            :disabled="!joinCode.trim()"
            class="w-full hb-btn-grape text-base"
          >
            Join room
          </button>
        </div>

        <!-- Host a room -->
        <div class="hb-card p-5 sm:p-7 space-y-4">
          <h2 class="text-xl sm:text-2xl font-extrabold text-ink">Host a room</h2>
          <div>
            <label class="block text-sm font-bold text-ink-muted mb-1.5">Pick a quiz deck</label>
            <select v-model="selectedQuizId" class="hb-input">
              <option :value="null" disabled>Select a quiz...</option>
              <option v-for="q in quizStore.quizzes" :key="q.id" :value="q.id">
                {{ q.title }} ({{ q.category }})
              </option>
            </select>
          </div>
          <button
            @click="handleCreate"
            :disabled="!selectedQuizId"
            class="w-full hb-btn-buzzer text-base"
          >
            Start room
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Copy, Plus, Check } from 'lucide-vue-next'
import { useGameStore } from '../store/game'
import { useQuizStore } from '../store/quizzes'
import { useAuthStore } from '../store/auth'
import { useNotificationStore } from '../store/notifications'
import UserAvatar from '../components/UserAvatar.vue'

const route = useRoute()
const router = useRouter()
const gameStore = useGameStore()
const quizStore = useQuizStore()
const authStore = useAuthStore()
const notifications = useNotificationStore()

const joinCode = ref(route.params.code || '')
const selectedQuizId = ref(route.query.quizId ? parseInt(route.query.quizId, 10) : null)

const lobby = computed(() => gameStore.lobby)
const isHost = computed(() => lobby.value?.host_id === authStore.user?.id)
const myReady = computed(() => {
  const me = lobby.value?.players?.find((p) => p.user_id === authStore.user?.id)
  return !!me?.ready
})

onMounted(async () => {
  gameStore.initializeWebSocket()
  await quizStore.fetchQuizzes()

  if (route.params.code) {
    gameStore.joinLobby(String(route.params.code))
  } else if (route.query.quizId && route.query.autocreate === '1') {
    const clubId = route.query.clubId ? parseInt(route.query.clubId, 10) : null
    gameStore.createLobby(parseInt(route.query.quizId, 10), clubId)
  } else if (!selectedQuizId.value && quizStore.quizzes.length > 0) {
    selectedQuizId.value = quizStore.quizzes[0].id
  }
})

watch(lobby, (newLobby) => {
  if (newLobby?.code && route.params.code !== newLobby.code) {
    router.replace(`/lobby/${newLobby.code}`)
  }
})

onBeforeUnmount(() => {
  if (gameStore.lobby && gameStore.gameStatus !== 'matched' && gameStore.gameStatus !== 'playing') {
    gameStore.leaveLobby()
  }
})

const handleJoin = () => {
  if (!joinCode.value.trim()) return
  gameStore.joinLobby(joinCode.value.trim().toUpperCase())
}

const handleCreate = () => {
  if (!selectedQuizId.value) return
  gameStore.createLobby(selectedQuizId.value, null)
}

const toggleReady = () => {
  gameStore.setLobbyReady(!myReady.value)
}

const handleLeave = () => {
  gameStore.leaveLobby()
  router.push('/lobby')
}

const copyCode = async () => {
  if (!lobby.value?.code) return
  try {
    await navigator.clipboard.writeText(lobby.value.code)
    notifications.success(`Room code ${lobby.value.code} copied — send it to your people!`, 'Invite ready')
  } catch {
    notifications.error('Failed to copy code')
  }
}
</script>
