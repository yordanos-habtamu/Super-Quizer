<template>
  <div class="min-h-screen bg-gradient-to-br from-gray-900 via-black to-gray-900 p-8">
    <div class="max-w-4xl mx-auto">
      <!-- Header -->
      <div class="mb-8">
        <h1 class="text-5xl font-bold text-white mb-4">👥 Friends</h1>
        <p class="text-gray-300 text-xl">Connect and compete with friends</p>
      </div>

      <!-- Add Friend Section -->
      <div class="bg-white/10 backdrop-blur-lg rounded-2xl p-6 border border-white/20 mb-8">
        <h2 class="text-2xl font-bold text-white mb-4">Add Friend</h2>
        <div class="flex gap-3">
          <input 
            v-model="searchUsername"
            type="text" 
            placeholder="Enter username..."
            class="flex-1 p-3 bg-white/5 border border-white/20 rounded-lg text-white placeholder-gray-400"
            @keyup.enter="sendFriendRequest"
          />
          <button 
            @click="sendFriendRequest"
            :disabled="!searchUsername || sending"
            class="px-6 py-3 bg-gradient-to-r from-green-600 to-emerald-600 hover:from-green-700 hover:to-emerald-700 text-white font-bold rounded-lg transition disabled:opacity-50"
          >
            {{ sending ? 'Sending...' : '➕ Send Request' }}
          </button>
        </div>
        <p v-if="addMessage" class="mt-3 text-sm" :class="addMessage.type === 'success' ? 'text-green-400' : 'text-red-400'">
          {{ addMessage.text }}
        </p>
      </div>

      <!-- Tabs -->
      <div class="flex gap-4 mb-8">
        <button 
          @click="activeTab = 'friends'"
          class="px-6 py-3 rounded-lg font-bold transition"
          :class="activeTab === 'friends' 
            ? 'bg-gradient-to-r from-green-600 to-emerald-600 text-white' 
            : 'bg-white/10 text-gray-300 hover:bg-white/20'"
        >
          Friends ({{ friends.length }})
        </button>
        <button 
          @click="activeTab = 'pending'"
          class="px-6 py-3 rounded-lg font-bold transition relative"
          :class="activeTab === 'pending' 
            ? 'bg-gradient-to-r from-green-600 to-emerald-600 text-white' 
            : 'bg-white/10 text-gray-300 hover:bg-white/20'"
        >
          Pending ({{ pendingRequests.length }})
          <span v-if="pendingRequests.length > 0" class="absolute -top-1 -right-1 w-5 h-5 bg-red-500 rounded-full text-xs flex items-center justify-center">
            {{ pendingRequests.length }}
          </span>
        </button>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="text-center py-12">
        <p class="text-2xl text-white">Loading...</p>
      </div>

      <!-- Friends List -->
      <div v-else-if="activeTab === 'friends'" class="space-y-3">
        <div v-if="friends.length === 0" class="text-center py-12 bg-white/10 backdrop-blur-lg rounded-xl border border-white/20">
          <p class="text-2xl text-gray-400">No friends yet</p>
          <p class="text-gray-500 mt-2">Add friends to compete and compare scores!</p>
        </div>
        
        <div 
          v-for="friend in friends" 
          :key="friend.id"
          class="bg-white/10 backdrop-blur-lg rounded-xl p-5 border border-white/20 hover:border-white/40 transition"
        >
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-4">
              <div class="w-14 h-14 rounded-full bg-gradient-to-br from-green-600 to-emerald-600 flex items-center justify-center text-2xl font-bold text-white">
                {{ friend.username?.charAt(0)?.toUpperCase() }}
              </div>
              <div>
                <h3 class="text-xl font-bold text-white">{{ friend.username }}</h3>
                <p class="text-sm text-gray-400">Level {{ friend.level }} • {{ friend.rank }}</p>
              </div>
            </div>
            <div class="flex items-center gap-3">
              <button 
                @click="removeFriend(friend.id)"
                class="px-4 py-2 bg-red-500/20 hover:bg-red-500/30 border border-red-500/50 text-red-300 rounded-lg font-semibold transition"
              >
                Remove
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Pending Requests -->
      <div v-else class="space-y-3">
        <div v-if="pendingRequests.length === 0" class="text-center py-12 bg-white/10 backdrop-blur-lg rounded-xl border border-white/20">
          <p class="text-2xl text-gray-400">No pending requests</p>
        </div>

        <div 
          v-for="request in pendingRequests" 
          :key="request.id"
          class="bg-white/10 backdrop-blur-lg rounded-xl p-5 border border-white/20"
        >
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-4">
              <div class="w-14 h-14 rounded-full bg-gradient-to-br from-yellow-600 to-orange-600 flex items-center justify-center text-2xl font-bold text-white">
                {{ request.username?.charAt(0)?.toUpperCase() }}
              </div>
              <div>
                <h3 class="text-xl font-bold text-white">{{ request.username }}</h3>
                <p class="text-sm text-gray-400">
                  {{ request.is_receiver ? 'Wants to be friends' : 'Request sent' }}
                </p>
              </div>
            </div>
            <div class="flex items-center gap-3">
              <button 
                v-if="request.is_receiver"
                @click="acceptRequest(request.id)"
                class="px-4 py-2 bg-green-500/20 hover:bg-green-500/30 border border-green-500/50 text-green-300 rounded-lg font-semibold transition"
              >
                ✓ Accept
              </button>
              <button 
                @click="rejectRequest(request.id)"
                class="px-4 py-2 bg-red-500/20 hover:bg-red-500/30 border border-red-500/50 text-red-300 rounded-lg font-semibold transition"
              >
                {{ request.is_receiver ? '✗ Reject' : 'Cancel' }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useAuthStore } from '../store/auth'
import api from '../services/api'

const authStore = useAuthStore()
const activeTab = ref('friends')
const loading = ref(false)
const sending = ref(false)
const searchUsername = ref('')
const addMessage = ref(null)

const friends = ref([])
const pendingRequests = ref([])

const fetchFriends = async () => {
  loading.value = true
  try {
    const response = await api.friends.getList()
    friends.value = response.data || []
  } catch (error) {
    console.error('Failed to fetch friends:', error)
    friends.value = []
  } finally {
    loading.value = false
  }
}

const fetchPendingRequests = async () => {
  try {
    const response = await api.friends.getPending()
    pendingRequests.value = response.data || []
  } catch (error) {
    console.error('Failed to fetch pending requests:', error)
    pendingRequests.value = []
  }
}

const sendFriendRequest = async () => {
  if (!searchUsername.value) return
  
  sending.value = true
  addMessage.value = null
  
  try {
    // Find user by username first
    const response = await api.friends.sendRequest(searchUsername.value)
    addMessage.value = { type: 'success', text: `Friend request sent to ${searchUsername.value}!` }
    searchUsername.value = ''
    await fetchPendingRequests()
  } catch (error) {
    addMessage.value = { 
      type: 'error', 
      text: error.response?.data?.error || 'Failed to send request' 
    }
  } finally {
    sending.value = false
  }
}

const acceptRequest = async (requestId) => {
  try {
    await api.friends.acceptRequest(requestId)
    await fetchFriends()
    await fetchPendingRequests()
  } catch (error) {
    console.error('Failed to accept request:', error)
  }
}

const rejectRequest = async (requestId) => {
  try {
    await api.friends.remove(requestId)
    await fetchPendingRequests()
  } catch (error) {
    console.error('Failed to reject request:', error)
  }
}

const removeFriend = async (friendshipId) => {
  if (!confirm('Are you sure you want to remove this friend?')) return
  
  try {
    await api.friends.remove(friendshipId)
    await fetchFriends()
  } catch (error) {
    console.error('Failed to remove friend:', error)
  }
}

onMounted(async () => {
  authStore.loadUserFromStorage()
  await Promise.all([fetchFriends(), fetchPendingRequests()])
})
</script>
