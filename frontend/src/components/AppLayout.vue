<template>
  <div class="min-h-[100dvh] bg-canvas text-ink flex flex-col">
    <!-- Sticky Crisp White Header -->
    <header class="sticky top-0 z-40 bg-white/95 backdrop-blur-md border-b-2 border-lavender-border pt-safe">
      <div class="max-w-7xl mx-auto px-3.5 sm:px-6 lg:px-8 h-14 sm:h-16 flex items-center justify-between gap-3">
        <!-- quibble Logo -->
        <router-link to="/dashboard" class="shrink-0">
          <QuibbleLogo size="sm" theme="light" class="sm:hidden" />
          <QuibbleLogo size="md" theme="light" class="hidden sm:inline-flex" />
        </router-link>

        <!-- Desktop Navigation -->
        <nav class="hidden lg:flex items-center gap-1.5">
          <router-link
            v-for="item in visibleDesktopNavItems"
            :key="item.to"
            :to="item.to"
            class="px-3.5 py-2 rounded-2xl text-sm font-bold transition flex items-center gap-1.5"
            :class="isActive(item.to)
              ? 'bg-grape text-white shadow-[0_3px_0_#261162]'
              : 'text-ink-muted hover:text-ink hover:bg-lavender-soft'"
          >
            <component :is="item.icon" class="w-4 h-4 shrink-0" :stroke-width="2.4" />
            <span>{{ item.label }}</span>
          </router-link>
        </nav>

        <!-- Right: Profile Pill & Desktop Logout -->
        <div class="flex items-center gap-2 sm:gap-2.5">
          <router-link
            to="/profile"
            class="flex items-center gap-2 px-2 py-1 sm:px-2.5 sm:py-1.5 rounded-2xl bg-lavender-soft hover:bg-lavender border border-lavender-border transition"
          >
            <UserAvatar
              :avatar="authStore.user?.avatar"
              :username="authStore.user?.username"
              size="sm"
            />
            <div class="text-left leading-tight pr-1">
              <p class="text-xs sm:text-sm font-extrabold text-ink truncate max-w-[84px] sm:max-w-[110px]">
                {{ authStore.user?.username || 'Player' }}
              </p>
              <p class="text-[11px] sm:text-xs text-grape font-bold">
                Lvl {{ authStore.user?.level || 1 }}
                <span class="hidden sm:inline"> • {{ authStore.user?.rank || 'Beginner' }}</span>
              </p>
            </div>
          </router-link>

          <button
            @click="handleLogout"
            class="hidden lg:inline-flex hb-btn-outline !py-2 !px-3.5 !min-h-0 text-sm"
          >
            <LogOut class="w-4 h-4" :stroke-width="2.4" />
            <span>Log out</span>
          </button>
        </div>
      </div>
    </header>

    <!-- Page Content (extra bottom space on mobile for fixed Bottom Tab Bar) -->
    <main class="flex-1 pb-24 lg:pb-8">
      <router-view />
    </main>

    <!-- Mobile Fixed Bottom Tab Bar -->
    <nav
      aria-label="Primary mobile navigation"
      class="lg:hidden fixed bottom-0 inset-x-0 z-40 bg-white/95 backdrop-blur-md border-t-2 border-lavender-border pb-safe shadow-[0_-4px_20px_rgba(30,18,64,0.08)]"
    >
      <div class="grid grid-cols-5 gap-1 px-2 pt-1.5 pb-1 max-w-lg mx-auto">
        <router-link
          v-for="tab in primaryMobileTabs"
          :key="tab.to"
          :to="tab.to"
          @click="moreSheetOpen = false"
          class="flex flex-col items-center justify-center py-1.5 rounded-2xl transition-all min-h-[52px]"
          :class="isActive(tab.to) && !moreSheetOpen
            ? 'bg-grape text-white shadow-[0_3px_0_#261162] -translate-y-0.5'
            : 'text-ink-muted active:bg-lavender-soft'"
        >
          <component :is="tab.icon" class="w-5 h-5" :stroke-width="2.4" />
          <span class="text-[11px] font-extrabold mt-1 leading-none">{{ tab.label }}</span>
        </router-link>

        <button
          type="button"
          @click="moreSheetOpen = !moreSheetOpen"
          class="flex flex-col items-center justify-center py-1.5 rounded-2xl transition-all min-h-[52px]"
          :class="moreSheetOpen || isMoreActive
            ? 'bg-grape text-white shadow-[0_3px_0_#261162] -translate-y-0.5'
            : 'text-ink-muted active:bg-lavender-soft'"
        >
          <X v-if="moreSheetOpen" class="w-5 h-5" :stroke-width="2.5" />
          <LayoutGrid v-else class="w-5 h-5" :stroke-width="2.4" />
          <span class="text-[11px] font-extrabold mt-1 leading-none">More</span>
        </button>
      </div>
    </nav>

    <!-- Mobile "More" Bottom Sheet -->
    <div
      v-if="moreSheetOpen"
      class="lg:hidden fixed inset-0 z-50 bg-ink/50 backdrop-blur-sm flex items-end"
      @click.self="moreSheetOpen = false"
    >
      <div class="w-full bg-white rounded-t-3xl border-t-2 border-ink p-5 pb-safe shadow-2xl space-y-4">
        <div class="w-12 h-1.5 bg-lavender-border rounded-full mx-auto"></div>

        <div class="flex items-center justify-between">
          <h2 class="text-lg font-extrabold text-ink">Explore quibble</h2>
          <button
            type="button"
            @click="moreSheetOpen = false"
            class="w-9 h-9 rounded-xl bg-lavender-soft text-ink flex items-center justify-center"
            aria-label="Close menu"
          >
            <X class="w-5 h-5" :stroke-width="2.5" />
          </button>
        </div>

        <div class="grid grid-cols-2 gap-2.5">
          <router-link
            v-for="item in visibleMoreMobileItems"
            :key="item.to"
            :to="item.to"
            @click="moreSheetOpen = false"
            class="flex items-center gap-3 p-3.5 rounded-2xl font-bold text-sm border transition"
            :class="isActive(item.to)
              ? 'bg-grape text-white border-grape shadow-[0_3px_0_#261162]'
              : 'bg-lavender-soft text-ink border-lavender-border active:bg-lavender'"
          >
            <component :is="item.icon" class="w-5 h-5 shrink-0" :stroke-width="2.4" />
            <span>{{ item.label }}</span>
          </router-link>
        </div>

        <button
          type="button"
          @click="handleLogout"
          class="w-full hb-btn-outline text-sm"
        >
          <LogOut class="w-4 h-4" :stroke-width="2.4" />
          <span>Log out</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  Home,
  Target,
  PartyPopper,
  Shield,
  ShieldCheck,
  Users,
  Trophy,
  History,
  Award,
  LayoutGrid,
  Sparkles,
  User,
  LogOut,
  X,
} from 'lucide-vue-next'
import { useAuthStore } from '../store/auth'
import { useGameStore } from '../store/game'
import { useNotificationStore } from '../store/notifications'
import ws from '../services/websocket'
import UserAvatar from './UserAvatar.vue'
import QuibbleLogo from './QuibbleLogo.vue'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const gameStore = useGameStore()
const notifications = useNotificationStore()

const moreSheetOpen = ref(false)

const navItems = [
  { to: '/dashboard', label: 'Home', icon: Home },
  { to: '/quizzes', label: 'Quizzes', icon: Target },
  { to: '/lobby', label: 'Party', icon: PartyPopper },
  { to: '/clubs', label: 'Clubs', icon: Shield },
  { to: '/friends', label: 'Friends', icon: Users },
  { to: '/leaderboard', label: 'Ranks', icon: Trophy },
  { to: '/history', label: 'History', icon: History },
  { to: '/achievements', label: 'Badges', icon: Award },
]

const primaryMobileTabs = [
  { to: '/dashboard', label: 'Home', icon: Home },
  { to: '/quizzes', label: 'Play', icon: Target },
  { to: '/lobby', label: 'Party', icon: PartyPopper },
  { to: '/leaderboard', label: 'Ranks', icon: Trophy },
]

const moreMobileItems = [
  { to: '/friends', label: 'Friends', icon: Users },
  { to: '/clubs', label: 'Clubs', icon: Shield },
  { to: '/history', label: 'History', icon: History },
  { to: '/achievements', label: 'Badges', icon: Award },
  { to: '/quizzes/new', label: 'Create Quiz', icon: Sparkles },
  { to: '/profile', label: 'Profile', icon: User },
]

const isAdmin = computed(() => Boolean(authStore.user?.is_admin))

const visibleDesktopNavItems = computed(() =>
  isAdmin.value
    ? [...navItems, { to: '/admin', label: 'Admin', icon: ShieldCheck }]
    : navItems
)

const visibleMoreMobileItems = computed(() =>
  isAdmin.value
    ? [{ to: '/admin', label: 'Admin', icon: ShieldCheck }, ...moreMobileItems]
    : moreMobileItems
)

const isActive = (path) => route.path === path || route.path.startsWith(path + '/')

const isMoreActive = computed(() =>
  visibleMoreMobileItems.value.some((item) => item.to !== '/quizzes/new' && isActive(item.to))
)

const onAchievementUnlocked = (ach) => {
  notifications.achievement(ach)
  authStore.refreshUser()
}

onMounted(() => {
  authStore.loadUserFromStorage()
  gameStore.initializeWebSocket()
  ws.on('achievement_unlocked', onAchievementUnlocked)
})

onBeforeUnmount(() => {
  ws.off('achievement_unlocked', onAchievementUnlocked)
})

const handleLogout = () => {
  moreSheetOpen.value = false
  authStore.logout()
  router.push('/login')
}
</script>
