<template>
  <div class="hb-page max-w-6xl">
    <div class="flex items-center justify-between gap-3">
      <div class="min-w-0">
        <h1 class="text-2xl sm:text-4xl font-extrabold text-ink">Clubs</h1>
        <p class="text-xs sm:text-lg text-ink-muted mt-0.5">Team up, share quizzes, and battle on club boards.</p>
      </div>
      <button @click="showCreateModal = true" class="hb-btn-buzzer !py-2.5 !px-3.5 sm:!px-5 text-xs sm:text-sm shrink-0">
        <Plus class="w-4 h-4" :stroke-width="2.6" />
        <span>Create</span>
      </button>
    </div>

    <!-- Join via Invite Code -->
    <div class="hb-card p-4 sm:p-5">
      <div class="flex flex-col sm:flex-row gap-2.5 sm:gap-3">
        <input
          v-model="inviteCode"
          type="text"
          autocapitalize="characters"
          placeholder="Got a club invite code? Enter it..."
          class="hb-input flex-1 uppercase tracking-widest font-bold"
          @keyup.enter="handleJoinByCode"
        />
        <button
          @click="handleJoinByCode"
          :disabled="!inviteCode.trim() || joiningCode"
          class="w-full sm:w-auto hb-btn-grape shrink-0 text-sm sm:text-base"
        >
          <KeyRound class="w-4 h-4" :stroke-width="2.4" />
          <span>{{ joiningCode ? 'Joining...' : 'Join with code' }}</span>
        </button>
      </div>
    </div>

    <!-- Tabs & Search -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
      <div class="grid grid-cols-2 sm:flex gap-2">
        <button @click="activeTab = 'mine'" :class="activeTab === 'mine' ? 'hb-tab-active' : 'hb-tab-idle'">
          My clubs ({{ clubsStore.myClubs.length }})
        </button>
        <button @click="activeTab = 'discover'" :class="activeTab === 'discover' ? 'hb-tab-active' : 'hb-tab-idle'">
          <Globe class="w-4 h-4" :stroke-width="2.4" />
          <span>Discover</span>
        </button>
      </div>

      <div v-if="activeTab === 'discover'" class="flex gap-2 w-full sm:w-auto">
        <input
          v-model="searchQuery"
          type="text"
          placeholder="Search public clubs..."
          class="hb-input !py-2 flex-1 sm:w-64"
          @keyup.enter="clubsStore.fetchPublicClubs(searchQuery)"
        />
        <button @click="clubsStore.fetchPublicClubs(searchQuery)" class="hb-btn-grape !py-2 !px-4 text-sm shrink-0">
          Search
        </button>
      </div>
    </div>

    <div v-if="clubsStore.loading" class="text-center py-12 text-ink-muted font-bold text-lg">
      Loading clubs...
    </div>

    <!-- My Clubs -->
    <div v-else-if="activeTab === 'mine'">
      <div v-if="clubsStore.myClubs.length === 0" class="hb-card p-8 sm:p-12 text-center">
        <p class="text-xl sm:text-2xl font-extrabold text-ink mb-2">No clubs yet</p>
        <p class="text-sm text-ink-muted mb-5">Start your own crew or join a public club!</p>
        <button @click="activeTab = 'discover'" class="w-full sm:w-auto hb-btn-lemon">
          Explore public clubs
        </button>
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-5">
        <router-link
          v-for="club in clubsStore.myClubs"
          :key="club.id"
          :to="`/clubs/${club.id}`"
          class="hb-card p-4 sm:p-6 hover:border-grape active:bg-lavender-soft transition block group"
        >
          <div class="flex items-start justify-between gap-2 mb-2">
            <h3 class="text-lg sm:text-xl font-extrabold text-ink group-hover:text-grape transition">{{ club.name }}</h3>
            <span class="px-2.5 py-0.5 rounded-full text-[11px] font-extrabold uppercase bg-lemon text-ink shrink-0">
              {{ club.user_role || 'member' }}
            </span>
          </div>
          <p class="text-ink-muted text-xs sm:text-sm mb-4 line-clamp-2">{{ club.description || 'No description provided.' }}</p>
          <div class="flex items-center justify-between text-xs font-bold text-ink-muted pt-3 border-t border-lavender-border">
            <span class="inline-flex items-center gap-1.5">
              <Users class="w-3.5 h-3.5" :stroke-width="2.4" />
              <span>{{ club.member_count }} {{ club.member_count === 1 ? 'member' : 'members' }}</span>
            </span>
            <span class="uppercase text-grape">{{ club.visibility }}</span>
          </div>
        </router-link>
      </div>
    </div>

    <!-- Discover -->
    <div v-else>
      <div v-if="clubsStore.publicClubs.length === 0" class="hb-card p-8 sm:p-12 text-center">
        <p class="text-xl sm:text-2xl font-extrabold text-ink">No public clubs found</p>
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-5">
        <div
          v-for="club in clubsStore.publicClubs"
          :key="club.id"
          class="hb-card p-4 sm:p-6 flex flex-col justify-between"
        >
          <div>
            <div class="flex items-start justify-between gap-2 mb-1.5">
              <router-link :to="`/clubs/${club.id}`" class="text-lg sm:text-xl font-extrabold text-ink hover:text-grape transition">
                {{ club.name }}
              </router-link>
              <span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-extrabold bg-lavender text-grape shrink-0">
                <Users class="w-3.5 h-3.5" :stroke-width="2.4" />
                <span>{{ club.member_count }}</span>
              </span>
            </div>
            <p class="text-ink-muted text-xs sm:text-sm mb-4">{{ club.description || 'No description provided.' }}</p>
          </div>

          <div class="grid grid-cols-2 gap-2">
            <router-link :to="`/clubs/${club.id}`" class="hb-btn-outline !py-2 text-sm">
              View
            </router-link>
            <button v-if="!club.is_member" @click="handleJoinPublic(club.id)" class="hb-btn-mint !py-2 text-sm">
              Join club
            </button>
            <span v-else class="inline-flex items-center justify-center gap-1 py-2.5 rounded-2xl bg-mint-soft text-mint-dark text-sm font-extrabold">
              <Check class="w-4 h-4" :stroke-width="2.8" />
              <span>Joined</span>
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- Create Club Modal (Bottom Sheet on Mobile) -->
    <div
      v-if="showCreateModal"
      class="fixed inset-0 z-50 bg-ink/60 backdrop-blur-sm flex items-end sm:items-center justify-center sm:p-4"
      @click.self="showCreateModal = false"
    >
      <div class="bg-white rounded-t-3xl sm:rounded-3xl p-6 sm:p-7 pb-safe sm:pb-7 max-w-md w-full shadow-2xl border-t-2 sm:border-2 border-ink max-h-[90dvh] overflow-y-auto">
        <div class="sm:hidden w-12 h-1.5 bg-lavender-border rounded-full mx-auto mb-4"></div>
        <div class="flex items-center justify-between mb-4 sm:mb-5">
          <h2 class="text-xl sm:text-2xl font-extrabold text-ink">Create a club</h2>
          <button @click="showCreateModal = false" class="text-ink-muted hover:text-ink p-1 rounded-lg" aria-label="Close modal">
            <X class="w-5 h-5" :stroke-width="2.5" />
          </button>
        </div>

        <form @submit.prevent="handleCreateClub" class="space-y-4">
          <div>
            <label class="block text-sm font-bold text-ink mb-1.5">Club name *</label>
            <input
              v-model="newClub.name"
              type="text"
              required
              minlength="3"
              maxlength="100"
              placeholder="e.g., Friday Trivia Crew"
              class="hb-input"
            />
          </div>

          <div>
            <label class="block text-sm font-bold text-ink mb-1.5">Description</label>
            <textarea
              v-model="newClub.description"
              rows="3"
              maxlength="500"
              placeholder="What’s your club about?"
              class="hb-input"
            ></textarea>
          </div>

          <div>
            <label class="block text-sm font-bold text-ink mb-1.5">Visibility</label>
            <select v-model="newClub.visibility" class="hb-input">
              <option value="public">Public (anyone can discover &amp; join)</option>
              <option value="private">Private (invite code required)</option>
            </select>
          </div>

          <div class="flex flex-col-reverse sm:flex-row gap-2.5 sm:gap-3 pt-1">
            <button type="button" @click="showCreateModal = false" class="w-full sm:flex-1 hb-btn-outline">
              Cancel
            </button>
            <button type="submit" :disabled="creating" class="w-full sm:flex-1 hb-btn-buzzer">
              {{ creating ? 'Creating...' : 'Create club' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Plus, KeyRound, Globe, Users, Check, X } from 'lucide-vue-next'
import { useClubsStore } from '../store/clubs'
import { useNotificationStore } from '../store/notifications'

const router = useRouter()
const clubsStore = useClubsStore()
const notifications = useNotificationStore()

const activeTab = ref('mine')
const searchQuery = ref('')
const inviteCode = ref('')
const joiningCode = ref(false)
const showCreateModal = ref(false)
const creating = ref(false)

const newClub = ref({
  name: '',
  description: '',
  visibility: 'public',
})

onMounted(async () => {
  await Promise.all([clubsStore.fetchMyClubs(), clubsStore.fetchPublicClubs()])
})

const handleCreateClub = async () => {
  creating.value = true
  try {
    const created = await clubsStore.createClub(newClub.value)
    notifications.success(`Created club "${created.name}"!`)
    showCreateModal.value = false
    newClub.value = { name: '', description: '', visibility: 'public' }
    router.push(`/clubs/${created.id}`)
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Failed to create club')
  } finally {
    creating.value = false
  }
}

const handleJoinPublic = async (clubId) => {
  try {
    await clubsStore.joinClub(clubId)
    notifications.success('Joined club!')
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Failed to join club')
  }
}

const handleJoinByCode = async () => {
  if (!inviteCode.value.trim()) return
  joiningCode.value = true
  try {
    const club = await clubsStore.joinByCode(inviteCode.value)
    notifications.success(`Joined "${club.name}"!`)
    inviteCode.value = ''
    router.push(`/clubs/${club.id}`)
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Invalid invite code')
  } finally {
    joiningCode.value = false
  }
}
</script>
