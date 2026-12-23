<template>
  <div class="hb-page max-w-4xl">
    <div v-if="loading" class="text-center py-14 text-ink-muted font-bold text-lg">
      Loading profile...
    </div>

    <div v-else-if="profile" class="space-y-5 sm:space-y-6">
      <!-- Profile Hero Banner -->
      <div class="bg-grape rounded-3xl p-5 sm:p-8 text-white shadow-[0_6px_0_#261162]">
        <div class="flex flex-col sm:flex-row items-center gap-4 sm:gap-6">
          <UserAvatar :avatar="profile.avatar" :username="profile.username" size="xl" />
          <div class="flex-1 text-center sm:text-left w-full">
            <h1 class="text-2xl sm:text-4xl font-extrabold">{{ profile.username }}</h1>
            <p class="text-lemon font-extrabold text-sm sm:text-lg mt-1">
              Lvl {{ profile.level }} • {{ profile.rank }} • {{ profile.elo_rating || 1000 }} ELO ({{ profile.elo_tier || 'Bronze' }})
            </p>
            <p class="text-xs text-white/80 font-semibold mt-1">
              Total XP: {{ (profile.total_xp ?? profile.xp ?? 0).toLocaleString() }}
            </p>

            <div v-if="isOwnProfile" class="mt-4 sm:max-w-md mx-auto sm:mx-0">
              <div class="flex justify-between text-xs font-bold text-white/85 mb-1.5">
                <span>Level {{ profile.level }} Progress</span>
                <span class="text-lemon">{{ profile.xp }} / {{ profile.xp_to_next_level || profile.level * 100 }} XP</span>
              </div>
              <div class="w-full h-3 bg-white/20 rounded-full overflow-hidden">
                <div class="h-full bg-lemon rounded-full transition-all duration-500" :style="{ width: `${xpProgressPercent}%` }"></div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Stats Summary -->
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 sm:gap-4">
        <div class="hb-card p-3.5 sm:p-4 text-center">
          <p class="text-[11px] sm:text-xs font-extrabold uppercase text-ink-muted">Matches</p>
          <p class="text-2xl font-extrabold text-ink mt-1">{{ stats.total_matches || 0 }}</p>
        </div>
        <div class="hb-card p-3.5 sm:p-4 text-center">
          <p class="text-[11px] sm:text-xs font-extrabold uppercase text-ink-muted">Wins</p>
          <p class="text-2xl font-extrabold text-mint-dark mt-1">{{ stats.wins || 0 }}</p>
        </div>
        <div class="hb-card p-3.5 sm:p-4 text-center">
          <p class="text-[11px] sm:text-xs font-extrabold uppercase text-ink-muted">Best Streak</p>
          <p class="text-2xl font-extrabold text-buzzer-dark mt-1">{{ stats.longest_streak || 0 }}</p>
        </div>
        <div class="hb-card p-3.5 sm:p-4 text-center">
          <p class="text-[11px] sm:text-xs font-extrabold uppercase text-ink-muted">Badges</p>
          <p class="text-2xl font-extrabold text-grape mt-1">{{ stats.total_achievements || 0 }}</p>
        </div>
      </div>

      <!-- Unlocked Achievements -->
      <div class="hb-card p-4 sm:p-6">
        <h2 class="text-lg sm:text-xl font-extrabold text-ink mb-3 sm:mb-4 flex items-center gap-2">
          <Award class="w-5 h-5 text-grape" :stroke-width="2.4" />
          <span>Unlocked Badges</span>
        </h2>
        <div v-if="unlockedAchievements.length === 0" class="text-sm font-medium text-ink-muted">
          No badges unlocked yet.
        </div>
        <div v-else class="flex flex-wrap gap-2.5 sm:gap-3">
          <div
            v-for="ach in unlockedAchievements"
            :key="ach.id"
            class="px-3.5 py-2 sm:px-4 sm:py-2.5 rounded-2xl bg-lemon-soft border border-lemon flex items-center gap-2.5"
          >
            <div class="w-8 h-8 rounded-xl bg-lemon text-ink flex items-center justify-center shrink-0">
              <AchievementIcon :name="ach.name" :icon="ach.icon" size-class="w-4 h-4" />
            </div>
            <div>
              <p class="text-xs sm:text-sm font-extrabold text-ink leading-tight">{{ ach.name }}</p>
              <p class="text-[11px] sm:text-xs font-bold text-grape">+{{ ach.xp_reward }} XP</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Own Settings -->
      <template v-if="isOwnProfile">
        <!-- Customize Profile -->
        <div class="hb-card p-4 sm:p-6 space-y-4 sm:space-y-5">
          <h2 class="text-lg sm:text-xl font-extrabold text-ink">Customize Profile</h2>

          <div>
            <label class="block text-sm font-bold text-ink mb-2">Pick an avatar</label>
            <div class="grid grid-cols-4 sm:grid-cols-8 gap-2 sm:gap-2.5">
              <button
                v-for="preset in AVATAR_PRESETS"
                :key="preset.id"
                type="button"
                @click="editForm.avatar = preset.id"
                :title="preset.label"
                class="p-2.5 min-h-[52px] rounded-2xl border-2 flex flex-col items-center justify-center transition"
                :class="editForm.avatar === preset.id
                  ? 'border-grape bg-lemon-soft scale-105 shadow-[0_3px_0_#3B1E8F] text-grape'
                  : 'border-lavender-border bg-lavender-soft hover:bg-lavender text-ink'"
              >
                <component :is="preset.icon" class="w-6 h-6" :stroke-width="2.4" />
              </button>
            </div>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-3.5 sm:gap-4">
            <div>
              <label class="block text-sm font-bold text-ink mb-1.5">Your nickname</label>
              <input v-model="editForm.username" type="text" minlength="3" maxlength="50" class="hb-input" />
            </div>
            <div>
              <label class="block text-sm font-bold text-ink mb-1.5">Or custom avatar URL</label>
              <input v-model="editForm.avatar" type="text" placeholder="https://... or preset:rocket" class="hb-input" />
            </div>
          </div>

          <button @click="saveProfile" :disabled="savingProfile" class="w-full sm:w-auto hb-btn-buzzer">
            {{ savingProfile ? 'Saving...' : 'Save profile' }}
          </button>
        </div>

        <!-- AI Provider Keys (BYOK) -->
        <div class="hb-card p-4 sm:p-6 space-y-4 sm:space-y-5">
          <div>
            <h2 class="text-lg sm:text-xl font-extrabold text-ink flex items-center gap-2">
              <Bot class="w-5 h-5 text-grape shrink-0" :stroke-width="2.4" />
              <span>AI Quiz Generator — API Keys (BYOK)</span>
            </h2>
            <p class="text-xs font-medium text-ink-muted mt-1">
              Encrypted with AES-256-GCM at rest and never sent back to the browser.
            </p>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
            <div
              v-for="item in llmKeys"
              :key="item.provider"
              class="p-3.5 sm:p-4 rounded-2xl bg-lavender-soft border border-lavender-border flex flex-col justify-between gap-2"
            >
              <div>
                <div class="flex items-center justify-between gap-2">
                  <span class="font-extrabold text-ink uppercase text-sm">{{ item.provider }}</span>
                  <span
                    class="px-2.5 py-0.5 rounded-full text-[11px] font-extrabold shrink-0"
                    :class="item.has_user_key
                      ? 'bg-mint text-ink'
                      : item.has_server_key
                        ? 'bg-sky text-ink'
                        : 'bg-lavender text-ink-muted'"
                  >
                    {{ item.has_user_key ? 'BYOK Active' : item.has_server_key ? 'Server Key' : 'Not Set' }}
                  </span>
                </div>
                <p class="text-xs font-semibold text-ink-muted mt-1 truncate">Model: {{ item.default_model }}</p>
              </div>
              <button
                v-if="item.has_user_key"
                @click="removeLLMKey(item.provider)"
                class="text-xs font-bold text-buzzer-dark hover:underline self-start py-1"
              >
                Remove key
              </button>
            </div>
          </div>

          <form @submit.prevent="saveLLMKey" class="grid grid-cols-1 md:grid-cols-4 gap-3 items-end">
            <div>
              <label class="block text-xs font-extrabold uppercase text-ink-muted mb-1">Provider</label>
              <select v-model="llmForm.provider" class="hb-input !py-2.5">
                <option value="gemini">Gemini</option>
                <option value="openai">OpenAI</option>
                <option value="anthropic">Anthropic</option>
              </select>
            </div>
            <div class="md:col-span-2">
              <label class="block text-xs font-extrabold uppercase text-ink-muted mb-1">API Key</label>
              <PasswordInput
                v-model="llmForm.apiKey"
                required
                minlength="8"
                placeholder="Paste your provider API key..."
                input-class="!py-2.5"
              />
            </div>
            <button type="submit" :disabled="savingLLMKey" class="w-full hb-btn-grape !py-2.5 text-sm">
              {{ savingLLMKey ? 'Saving...' : 'Save key' }}
            </button>
          </form>
        </div>

        <!-- Connected Social Accounts -->
        <div class="hb-card p-4 sm:p-6 space-y-4">
          <div>
            <h2 class="text-lg sm:text-xl font-extrabold text-ink">Connected Accounts</h2>
            <p class="text-xs sm:text-sm text-ink-muted font-medium mt-0.5">
              Link Google or Facebook for one-tap sign-in on any device.
            </p>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div
              v-for="provider in socialProviders"
              :key="provider.id"
              class="p-3.5 rounded-2xl bg-lavender-soft border border-lavender-border flex items-center justify-between gap-3"
            >
              <div class="min-w-0">
                <p class="font-extrabold text-sm text-ink">{{ provider.label }}</p>
                <p class="text-xs font-semibold" :class="isProviderConnected(provider.id) ? 'text-mint-dark' : 'text-ink-muted'">
                  {{ isProviderConnected(provider.id) ? 'Connected' : 'Not connected' }}
                </p>
              </div>
              <button
                v-if="isProviderConnected(provider.id)"
                type="button"
                @click="disconnectOAuth(provider.id)"
                :disabled="oauthBusy === provider.id"
                class="hb-btn-outline !py-1.5 !px-3 !min-h-[36px] text-xs shrink-0"
              >
                {{ oauthBusy === provider.id ? '...' : 'Disconnect' }}
              </button>
              <button
                v-else
                type="button"
                @click="connectOAuth(provider.id)"
                :disabled="oauthBusy === provider.id"
                class="hb-btn-grape !py-1.5 !px-3.5 !min-h-[36px] text-xs shrink-0"
              >
                {{ oauthBusy === provider.id ? '...' : 'Connect' }}
              </button>
            </div>
          </div>
        </div>

        <!-- Change / Set Password -->
        <div class="hb-card p-4 sm:p-6 space-y-4">
          <div>
            <h2 class="text-lg sm:text-xl font-extrabold text-ink">
              {{ profile.has_password === false ? 'Set a Password' : 'Change Password' }}
            </h2>
            <p v-if="profile.has_password === false" class="text-xs sm:text-sm text-ink-muted font-medium mt-0.5">
              You signed in with a social account. Add a password anytime if you also want email sign-in.
            </p>
          </div>
          <form
            @submit.prevent="handleChangePassword"
            class="grid grid-cols-1 gap-3.5 items-end"
            :class="profile.has_password === false ? 'md:grid-cols-2' : 'md:grid-cols-3'"
          >
            <div v-if="profile.has_password !== false">
              <label class="block text-xs font-extrabold uppercase text-ink-muted mb-1">Current password</label>
              <PasswordInput v-model="passwordForm.current" autocomplete="current-password" required input-class="!py-2.5" />
            </div>
            <div>
              <label class="block text-xs font-extrabold uppercase text-ink-muted mb-1">New password</label>
              <PasswordInput v-model="passwordForm.next" autocomplete="new-password" required minlength="6" input-class="!py-2.5" />
            </div>
            <button type="submit" :disabled="savingPassword" class="w-full hb-btn-outline !py-2.5 text-sm">
              {{ savingPassword ? 'Saving...' : (profile.has_password === false ? 'Set password' : 'Update password') }}
            </button>
          </form>
        </div>

        <!-- Quick Mobile Sign Out -->
        <div class="lg:hidden pt-1">
          <button @click="handleLogout" class="w-full hb-btn-outline text-sm">
            <LogOut class="w-4 h-4" :stroke-width="2.4" />
            <span>Log out of quibble</span>
          </button>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Award, Bot, LogOut } from 'lucide-vue-next'
import api from '../services/api'
import { useAuthStore } from '../store/auth'
import { useNotificationStore } from '../store/notifications'
import UserAvatar from '../components/UserAvatar.vue'
import AchievementIcon from '../components/AchievementIcon.vue'
import PasswordInput from '../components/PasswordInput.vue'
import { AVATAR_PRESETS } from '../constants/avatars'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const notifications = useNotificationStore()

const loading = ref(false)
const savingProfile = ref(false)
const savingPassword = ref(false)
const profile = ref(null)
const stats = ref({})
const achievements = ref([])

const editForm = ref({ username: '', avatar: '' })
const passwordForm = ref({ current: '', next: '' })
const llmKeys = ref([])
const savingLLMKey = ref(false)
const llmForm = ref({ provider: 'gemini', apiKey: '' })
const oauthBusy = ref('')
const socialProviders = [
  { id: 'google', label: 'Google' },
  { id: 'facebook', label: 'Facebook' },
]

const isProviderConnected = (providerId) =>
  Array.isArray(profile.value?.connected_providers) &&
  profile.value.connected_providers.includes(providerId)

const targetUserId = computed(() => (route.params.id ? parseInt(route.params.id, 10) : null))
const isOwnProfile = computed(() => !targetUserId.value || targetUserId.value === authStore.user?.id)
const unlockedAchievements = computed(() => achievements.value.filter((a) => a.unlocked))

const xpProgressPercent = computed(() => {
  if (!profile.value) return 0
  const threshold = profile.value.xp_to_next_level || profile.value.level * 100 || 100
  return Math.min(100, Math.round(((profile.value.xp || 0) / threshold) * 100))
})

const loadProfile = async () => {
  loading.value = true
  try {
    if (isOwnProfile.value) {
      await authStore.refreshUser()
      const [statsRes, achRes, keysRes] = await Promise.all([
        api.users.getStats(),
        api.achievements.getAll(),
        api.llm.listKeys().catch(() => ({ data: [] })),
      ])
      profile.value = authStore.user
      stats.value = statsRes.data || {}
      achievements.value = achRes.data || []
      llmKeys.value = keysRes.data || []
      editForm.value = {
        username: profile.value?.username || '',
        avatar: profile.value?.avatar || '',
      }
    } else {
      const [profRes, statsRes, achRes] = await Promise.all([
        api.users.getProfile(targetUserId.value),
        api.users.getPublicStats(targetUserId.value),
        api.users.getPublicAchievements(targetUserId.value),
      ])
      profile.value = profRes.data
      stats.value = statsRes.data || {}
      achievements.value = achRes.data || []
    }
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Could not load profile')
    router.push('/dashboard')
  } finally {
    loading.value = false
  }
}

const saveProfile = async () => {
  savingProfile.value = true
  try {
    const res = await api.users.updateProfile({
      username: editForm.value.username,
      avatar: editForm.value.avatar,
    })
    profile.value = res.data
    authStore.user = res.data
    localStorage.setItem('user', JSON.stringify(res.data))
    notifications.success('Profile updated!')
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Failed to update profile')
  } finally {
    savingProfile.value = false
  }
}

const handleChangePassword = async () => {
  savingPassword.value = true
  try {
    await api.users.changePassword(passwordForm.value.current, passwordForm.value.next)
    notifications.success(profile.value?.has_password === false ? 'Password set!' : 'Password updated!')
    passwordForm.value = { current: '', next: '' }
    await authStore.refreshUser()
    if (profile.value) {
      profile.value.has_password = true
    }
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Failed to update password')
  } finally {
    savingPassword.value = false
  }
}

const connectOAuth = async (provider) => {
  oauthBusy.value = provider
  try {
    const res = await api.users.startLinkOAuth(provider)
    if (res.data?.auth_url) {
      window.location.href = res.data.auth_url
    }
  } catch (err) {
    notifications.error(err.response?.data?.error || `Could not start ${provider} linking`)
    oauthBusy.value = ''
  }
}

const disconnectOAuth = async (provider) => {
  if (!confirm(`Disconnect ${provider} from your quibble account?`)) return
  oauthBusy.value = provider
  try {
    const res = await api.users.unlinkOAuth(provider)
    if (profile.value) {
      profile.value.connected_providers = res.data?.connected_providers || []
    }
    await authStore.refreshUser()
    notifications.success(`${provider[0].toUpperCase() + provider.slice(1)} disconnected`)
  } catch (err) {
    notifications.error(err.response?.data?.error || `Could not disconnect ${provider}`)
  } finally {
    oauthBusy.value = ''
  }
}

const saveLLMKey = async () => {
  if (!llmForm.value.apiKey.trim()) return
  savingLLMKey.value = true
  try {
    await api.llm.saveKey(llmForm.value.provider, llmForm.value.apiKey.trim())
    notifications.success(`Saved encrypted ${llmForm.value.provider} API key!`)
    llmForm.value.apiKey = ''
    const keysRes = await api.llm.listKeys()
    llmKeys.value = keysRes.data || []
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Failed to save API key')
  } finally {
    savingLLMKey.value = false
  }
}

const removeLLMKey = async (provider) => {
  if (!confirm(`Remove your stored ${provider} API key?`)) return
  try {
    await api.llm.deleteKey(provider)
    notifications.success(`Removed ${provider} API key`)
    const keysRes = await api.llm.listKeys()
    llmKeys.value = keysRes.data || []
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Failed to remove API key')
  }
}

const handleLogout = () => {
  authStore.logout()
  router.push('/login')
}

onMounted(() => {
  if (route.query.oauth_linked) {
    notifications.success(`${String(route.query.oauth_linked)} account linked!`)
    router.replace({ path: route.path })
  } else if (route.query.oauth_error) {
    notifications.error(String(route.query.oauth_error))
    router.replace({ path: route.path })
  }
  loadProfile()
})
watch(() => route.params.id, loadProfile)
</script>
