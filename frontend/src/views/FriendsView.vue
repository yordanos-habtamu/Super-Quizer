<template>
  <div class="hb-page max-w-4xl">
    <div>
      <h1 class="text-2xl sm:text-4xl font-extrabold text-ink">Friends</h1>
      <p class="text-xs sm:text-lg text-ink-muted mt-0.5">Bring your people in and challenge them head-to-head.</p>
    </div>

    <!-- Add Friend Card -->
    <div class="hb-card p-4 sm:p-6">
      <h2 class="text-base sm:text-lg font-extrabold text-ink mb-2.5 sm:mb-3">Add a friend by nickname</h2>
      <div class="flex flex-col sm:flex-row gap-2.5 sm:gap-3">
        <input
          v-model="searchUsername"
          type="text"
          placeholder="Enter username..."
          class="hb-input flex-1"
          @keyup.enter="sendFriendRequest"
        />
        <button
          @click="sendFriendRequest"
          :disabled="!searchUsername || sending"
          class="w-full sm:w-auto hb-btn-buzzer shrink-0 text-sm sm:text-base"
        >
          <Plus class="w-4 h-4" :stroke-width="2.6" />
          <span>{{ sending ? 'Sending...' : 'Send request' }}</span>
        </button>
      </div>
      <p
        v-if="addMessage"
        class="mt-3 text-xs sm:text-sm font-bold"
        :class="addMessage.type === 'success' ? 'text-mint-dark' : 'text-buzzer-dark'"
      >
        {{ addMessage.text }}
      </p>
    </div>

    <!-- Tabs -->
    <div class="grid grid-cols-3 sm:flex gap-2">
      <button @click="activeTab = 'friends'" :class="activeTab === 'friends' ? 'hb-tab-active' : 'hb-tab-idle'" class="!px-2 sm:!px-5 text-xs sm:text-sm">
        Friends ({{ friends.length }})
      </button>
      <button @click="activeTab = 'pending'" :class="activeTab === 'pending' ? 'hb-tab-active' : 'hb-tab-idle'" class="!px-2 sm:!px-5 text-xs sm:text-sm">
        <span>Pending</span>
        <span
          v-if="pendingRequests.length > 0"
          class="px-1.5 py-0.5 rounded-full bg-buzzer text-ink text-[11px] font-extrabold"
        >
          {{ pendingRequests.length }}
        </span>
      </button>
      <button @click="activeTab = 'blocked'" :class="activeTab === 'blocked' ? 'hb-tab-active' : 'hb-tab-idle'" class="!px-2 sm:!px-5 text-xs sm:text-sm">
        Blocked ({{ blockedUsers.length }})
      </button>
    </div>

    <div v-if="loading" class="text-center py-12 text-ink-muted font-bold text-lg">
      Loading...
    </div>

    <!-- Friends List -->
    <div v-else-if="activeTab === 'friends'" class="space-y-3">
      <div v-if="friends.length === 0" class="hb-card p-8 sm:p-12 text-center">
        <p class="text-xl sm:text-2xl font-extrabold text-ink">No friends yet</p>
        <p class="text-sm text-ink-muted mt-1">Invite your people to challenge them anytime!</p>
      </div>

      <div
        v-for="friend in friends"
        :key="friend.id"
        class="hb-card p-4 sm:p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-3.5"
      >
        <router-link :to="`/users/${friend.friend_id}`" class="flex items-center gap-3 group min-w-0">
          <div class="relative shrink-0">
            <UserAvatar :avatar="friend.avatar" :username="friend.username" size="md" />
            <span
              class="absolute -bottom-0.5 -right-0.5 w-3.5 h-3.5 rounded-full border-2 border-white"
              :class="presenceDotClass(friend.presence)"
              :title="presenceLabel(friend.presence)"
            ></span>
          </div>
          <div class="min-w-0">
            <h3 class="text-base sm:text-lg font-extrabold text-ink group-hover:text-grape transition truncate">
              {{ friend.username }}
            </h3>
            <p class="text-xs sm:text-sm font-semibold text-ink-muted truncate">
              Lvl {{ friend.level }} • {{ friend.rank }} •
              <span :class="presenceTextClass(friend.presence)">{{ presenceLabel(friend.presence) }}</span>
            </p>
          </div>
        </router-link>

        <div class="flex items-center gap-2 w-full sm:w-auto">
          <button @click="openChallengeModal(friend)" class="flex-1 sm:flex-initial hb-btn-lemon !py-2 !px-3.5 text-xs sm:text-sm">
            <Swords class="w-4 h-4" :stroke-width="2.4" />
            <span>Challenge</span>
          </button>
          <button @click="removeFriend(friend.id)" class="hb-btn-outline !py-2 !px-3 text-xs">
            Remove
          </button>
          <button @click="blockFriend(friend)" class="hb-btn-muted !py-2 !px-3 text-xs hover:!bg-buzzer-soft hover:!text-buzzer-dark">
            Block
          </button>
        </div>
      </div>
    </div>

    <!-- Pending Requests -->
    <div v-else-if="activeTab === 'pending'" class="space-y-3">
      <div v-if="pendingRequests.length === 0" class="hb-card p-8 sm:p-12 text-center">
        <p class="text-lg sm:text-xl font-extrabold text-ink">No pending requests</p>
      </div>

      <div
        v-for="request in pendingRequests"
        :key="request.id"
        class="hb-card p-4 sm:p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-3.5"
      >
        <div class="flex items-center gap-3 min-w-0">
          <UserAvatar :avatar="request.avatar" :username="request.username" size="md" />
          <div class="min-w-0">
            <h3 class="text-base sm:text-lg font-extrabold text-ink truncate">{{ request.username }}</h3>
            <p class="text-xs sm:text-sm text-ink-muted">
              {{ request.is_receiver ? 'Wants to be friends' : 'Request sent' }}
            </p>
          </div>
        </div>
        <div class="flex items-center gap-2 w-full sm:w-auto">
          <button v-if="request.is_receiver" @click="acceptRequest(request.id)" class="flex-1 sm:flex-initial hb-btn-mint !py-2 !px-4 text-sm">
            <Check class="w-4 h-4" :stroke-width="2.8" />
            <span>Accept</span>
          </button>
          <button @click="rejectRequest(request.id)" class="flex-1 sm:flex-initial hb-btn-outline !py-2 !px-4 text-sm">
            {{ request.is_receiver ? 'Decline' : 'Cancel' }}
          </button>
        </div>
      </div>
    </div>

    <!-- Blocked Users -->
    <div v-else class="space-y-3">
      <div v-if="blockedUsers.length === 0" class="hb-card p-8 sm:p-12 text-center">
        <p class="text-lg sm:text-xl font-extrabold text-ink">No blocked users</p>
      </div>
      <div
        v-for="blocked in blockedUsers"
        :key="blocked.id"
        class="hb-card p-4 sm:p-5 flex items-center justify-between gap-3"
      >
        <div class="flex items-center gap-3 min-w-0">
          <UserAvatar :avatar="blocked.avatar" :username="blocked.username" size="md" />
          <div class="min-w-0">
            <h3 class="text-base sm:text-lg font-extrabold text-ink truncate">{{ blocked.username }}</h3>
            <p class="text-xs font-bold text-ink-muted">Blocked</p>
          </div>
        </div>
        <button @click="unblockUser(blocked.friend_id)" class="hb-btn-outline !py-2 !px-3.5 text-xs sm:text-sm shrink-0">
          Unblock
        </button>
      </div>
    </div>

    <!-- Challenge Friend Modal (Bottom Sheet on Mobile) -->
    <div
      v-if="challengeTarget"
      class="fixed inset-0 z-50 bg-ink/60 backdrop-blur-sm flex items-end sm:items-center justify-center sm:p-4"
      @click.self="challengeTarget = null"
    >
      <div class="bg-white rounded-t-3xl sm:rounded-3xl p-6 sm:p-7 pb-safe sm:pb-7 max-w-md w-full shadow-2xl border-t-2 sm:border-2 border-ink space-y-4">
        <div class="sm:hidden w-12 h-1.5 bg-lavender-border rounded-full mx-auto"></div>
        <div class="flex items-center justify-between gap-2">
          <h2 class="text-xl sm:text-2xl font-extrabold text-ink truncate flex items-center gap-2">
            <Swords class="w-5 h-5 text-grape shrink-0" :stroke-width="2.5" />
            <span class="truncate">Challenge {{ challengeTarget.username }}</span>
          </h2>
          <button @click="challengeTarget = null" class="text-ink-muted hover:text-ink p-1 rounded-lg" aria-label="Close modal">
            <X class="w-5 h-5" :stroke-width="2.5" />
          </button>
        </div>
        <p class="text-sm text-ink-muted">Pick a quiz deck for your 1v1 showdown:</p>
        <select v-model="selectedChallengeQuizId" class="hb-input">
          <option v-for="q in availableQuizzes" :key="q.id" :value="q.id">
            {{ q.title }} ({{ q.category }} • {{ q.difficulty }})
          </option>
        </select>
        <div class="flex flex-col-reverse sm:flex-row gap-2.5 sm:gap-3 pt-1">
          <button @click="challengeTarget = null" class="w-full sm:flex-1 hb-btn-outline">Cancel</button>
          <button @click="sendDirectChallenge" :disabled="!selectedChallengeQuizId" class="w-full sm:flex-1 hb-btn-buzzer">
            Send challenge
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount } from 'vue'
import { Plus, Swords, Check, X } from 'lucide-vue-next'
import { useAuthStore } from '../store/auth'
import { useGameStore } from '../store/game'
import { useNotificationStore } from '../store/notifications'
import api from '../services/api'
import ws from '../services/websocket'
import UserAvatar from '../components/UserAvatar.vue'

const authStore = useAuthStore()
const gameStore = useGameStore()
const notifications = useNotificationStore()
const activeTab = ref('friends')
const loading = ref(false)
const sending = ref(false)
const searchUsername = ref('')
const addMessage = ref(null)

const friends = ref([])
const pendingRequests = ref([])
const blockedUsers = ref([])
const availableQuizzes = ref([])
const challengeTarget = ref(null)
const selectedChallengeQuizId = ref(null)

const fetchFriends = async () => {
  loading.value = true
  try {
    const response = await api.friends.getList()
    friends.value = response.data || []
  } catch {
    friends.value = []
  } finally {
    loading.value = false
  }
}

const fetchPendingRequests = async () => {
  try {
    const response = await api.friends.getPending()
    pendingRequests.value = response.data || []
  } catch {
    pendingRequests.value = []
  }
}

const sendFriendRequest = async () => {
  if (!searchUsername.value) return
  sending.value = true
  addMessage.value = null
  try {
    await api.friends.sendRequest(searchUsername.value)
    addMessage.value = { type: 'success', text: `Friend request sent to ${searchUsername.value}!` }
    searchUsername.value = ''
    await fetchPendingRequests()
  } catch (error) {
    addMessage.value = {
      type: 'error',
      text: error.response?.data?.error || 'Failed to send request',
    }
  } finally {
    sending.value = false
  }
}

const acceptRequest = async (requestId) => {
  await api.friends.acceptRequest(requestId)
  await Promise.all([fetchFriends(), fetchPendingRequests()])
}

const rejectRequest = async (requestId) => {
  await api.friends.remove(requestId)
  await fetchPendingRequests()
}

const removeFriend = async (friendshipId) => {
  if (!confirm('Remove this friend?')) return
  await api.friends.remove(friendshipId)
  await fetchFriends()
}

const openChallengeModal = async (friend) => {
  challengeTarget.value = friend
  if (availableQuizzes.value.length === 0) {
    try {
      const res = await api.quizzes.list({ limit: 50 })
      availableQuizzes.value = res.data || []
    } catch {
      availableQuizzes.value = []
    }
  }
  if (availableQuizzes.value.length > 0 && !selectedChallengeQuizId.value) {
    selectedChallengeQuizId.value = availableQuizzes.value[0].id
  }
}

const sendDirectChallenge = () => {
  if (!challengeTarget.value || !selectedChallengeQuizId.value) return
  gameStore.sendChallenge(challengeTarget.value.friend_id, selectedChallengeQuizId.value, false)
  challengeTarget.value = null
}

const presenceDotClass = (p) => {
  if (p === 'in_match') return 'bg-lemon'
  if (p === 'online') return 'bg-mint'
  return 'bg-lavender-border'
}

const presenceTextClass = (p) => {
  if (p === 'in_match') return 'text-grape font-extrabold'
  if (p === 'online') return 'text-mint-dark font-extrabold'
  return 'text-ink-subtle'
}

const presenceLabel = (p) => {
  if (p === 'in_match') return 'In Match'
  if (p === 'online') return 'Online'
  return 'Offline'
}

const fetchBlockedUsers = async () => {
  try {
    const res = await api.friends.getBlocked()
    blockedUsers.value = res.data || []
  } catch {
    blockedUsers.value = []
  }
}

const blockFriend = async (friend) => {
  if (!confirm(`Block ${friend.username}?`)) return
  try {
    await api.friends.block(friend.friend_id)
    notifications.success(`Blocked ${friend.username}`)
    await Promise.all([fetchFriends(), fetchBlockedUsers()])
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Failed to block user')
  }
}

const unblockUser = async (targetUserId) => {
  try {
    await api.friends.unblock(targetUserId)
    notifications.success('User unblocked')
    await fetchBlockedUsers()
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Failed to unblock user')
  }
}

const onPresenceUpdate = (data) => {
  if (!data?.user_id) return
  const match = friends.value.find((f) => f.friend_id === data.user_id)
  if (match) {
    match.presence = data.status
  }
}

onMounted(async () => {
  authStore.loadUserFromStorage()
  ws.on('presence_update', onPresenceUpdate)
  await Promise.all([fetchFriends(), fetchPendingRequests(), fetchBlockedUsers()])
})

onBeforeUnmount(() => {
  ws.off('presence_update', onPresenceUpdate)
})
</script>
