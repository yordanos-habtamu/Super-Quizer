<template>
  <div class="hb-page max-w-6xl">
    <!-- Header -->
    <div class="flex items-center justify-between gap-3">
      <div class="min-w-0">
        <h1 class="text-2xl sm:text-4xl font-extrabold text-ink">Quizzes</h1>
        <p class="text-xs sm:text-lg text-ink-muted mt-0.5">Pick a deck for solo, 1v1, or party night.</p>
      </div>
      <router-link to="/quizzes/new" class="hb-btn-buzzer !py-2.5 !px-3.5 sm:!px-5 text-xs sm:text-sm shrink-0">
        <Plus class="w-4 h-4" :stroke-width="2.6" />
        <span>Create<span class="hidden sm:inline"> quiz</span></span>
      </router-link>
    </div>

    <!-- Tabs -->
    <div class="grid grid-cols-2 sm:flex gap-2 sm:gap-2.5">
      <button
        @click="activeTab = 'browse'"
        :class="activeTab === 'browse' ? 'hb-tab-active' : 'hb-tab-idle'"
      >
        <Globe class="w-4 h-4" :stroke-width="2.4" />
        <span>Browse decks</span>
      </button>
      <button
        @click="switchToMine"
        :class="activeTab === 'mine' ? 'hb-tab-active' : 'hb-tab-idle'"
      >
        <Pencil class="w-4 h-4" :stroke-width="2.4" />
        <span>My quizzes ({{ quizStore.myQuizzes.length }})</span>
      </button>
    </div>

    <!-- Browse Tab -->
    <template v-if="activeTab === 'browse'">
      <!-- Search + Collapsible Mobile Filters -->
      <div class="hb-card p-4 sm:p-6 space-y-3 sm:space-y-4">
        <div class="flex gap-2">
          <input
            v-model="quizStore.filters.q"
            type="text"
            placeholder="Search topic or title..."
            class="hb-input flex-1"
            @keyup.enter="quizStore.fetchQuizzes()"
          />
          <button
            type="button"
            @click="showMobileFilters = !showMobileFilters"
            class="md:hidden hb-btn-outline !px-3.5 text-sm shrink-0 relative"
            aria-label="Toggle filters"
          >
            <SlidersHorizontal class="w-4 h-4" :stroke-width="2.4" />
            <span
              v-if="hasActiveFilters"
              class="absolute -top-1 -right-1 w-3 h-3 rounded-full bg-buzzer border-2 border-white"
            ></span>
          </button>
          <button @click="quizStore.fetchQuizzes()" class="hidden md:inline-flex hb-btn-grape !px-5 text-sm shrink-0">
            Search
          </button>
        </div>

        <div
          class="grid-cols-1 sm:grid-cols-2 gap-3"
          :class="showMobileFilters ? 'grid' : 'hidden md:grid'"
        >
          <div>
            <label class="block text-xs font-extrabold uppercase text-ink-muted mb-1">Category</label>
            <select
              v-model="quizStore.filters.category"
              @change="quizStore.fetchQuizzes()"
              class="hb-input"
            >
              <option value="">All Categories</option>
              <option v-for="cat in quizStore.categories" :key="cat" :value="cat">
                {{ cat }}
              </option>
            </select>
          </div>
          <div>
            <label class="block text-xs font-extrabold uppercase text-ink-muted mb-1">Difficulty</label>
            <select
              v-model="quizStore.filters.difficulty"
              @change="quizStore.fetchQuizzes()"
              class="hb-input"
            >
              <option value="">All Levels</option>
              <option value="easy">Easy</option>
              <option value="medium">Medium</option>
              <option value="hard">Hard</option>
            </select>
          </div>
        </div>

        <div
          v-if="hasActiveFilters || showMobileFilters"
          class="flex items-center justify-end gap-2 pt-1"
        >
          <button
            v-if="hasActiveFilters"
            @click="quizStore.clearFilters()"
            class="hb-btn-muted !py-2 !px-3.5 !min-h-[38px] text-xs"
          >
            Clear filters
          </button>
          <button
            @click="quizStore.fetchQuizzes()"
            class="md:hidden hb-btn-grape !py-2 !px-4 !min-h-[38px] text-xs"
          >
            Apply
          </button>
        </div>
      </div>

      <div v-if="quizStore.loading" class="text-center py-12 text-ink-muted font-bold text-lg">
        Loading decks...
      </div>

      <div v-else-if="quizStore.quizzes.length === 0" class="hb-card p-8 sm:p-12 text-center">
        <p class="text-xl sm:text-2xl font-extrabold text-ink">No quizzes match that filter</p>
        <p class="text-sm text-ink-muted mt-1">Try another category or spin up your own deck!</p>
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-5">
        <div
          v-for="quiz in quizStore.quizzes"
          :key="quiz.id"
          class="hb-card p-4 sm:p-6 flex flex-col justify-between hover:border-grape/50 transition"
        >
          <div class="mb-4 sm:mb-5">
            <div class="flex flex-wrap gap-1.5 sm:gap-2 mb-2.5">
              <span
                class="px-2.5 py-0.5 sm:px-3 sm:py-1 rounded-full text-[11px] sm:text-xs font-extrabold uppercase"
                :class="{
                  'bg-mint text-ink': quiz.difficulty === 'easy',
                  'bg-lemon text-ink': quiz.difficulty === 'medium',
                  'bg-buzzer text-ink': quiz.difficulty === 'hard'
                }"
              >
                {{ quiz.difficulty }}
              </span>
              <span class="px-2.5 py-0.5 sm:px-3 sm:py-1 rounded-full bg-lavender text-grape text-[11px] sm:text-xs font-extrabold">
                {{ quiz.category }}
              </span>
              <span v-if="quiz.question_count" class="px-2.5 py-0.5 sm:px-3 sm:py-1 rounded-full bg-sky-soft text-ink text-[11px] sm:text-xs font-extrabold">
                {{ quiz.question_count }} Qs
              </span>
            </div>
            <h3 class="text-lg sm:text-xl font-extrabold text-ink mb-1">{{ quiz.title }}</h3>
            <p class="text-ink-muted text-xs sm:text-sm line-clamp-2">{{ quiz.description || 'Test your trivia chops!' }}</p>
          </div>

          <div class="space-y-2">
            <button @click="playQuiz(quiz.id)" class="w-full hb-btn-buzzer !py-2.5 text-sm">
              <Swords class="w-4 h-4" :stroke-width="2.5" />
              <span>Start 1v1</span>
            </button>
            <div class="grid grid-cols-2 gap-2">
              <button @click="playSolo(quiz.id)" class="hb-btn-mint !py-2 !px-3 text-xs sm:text-sm">
                <Target class="w-4 h-4" :stroke-width="2.4" />
                <span>Solo</span>
              </button>
              <button @click="hostParty(quiz.id)" class="hb-btn-lemon !py-2 !px-3 text-xs sm:text-sm">
                <PartyPopper class="w-4 h-4" :stroke-width="2.4" />
                <span>Party</span>
              </button>
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- My Quizzes Tab -->
    <template v-else>
      <div v-if="quizStore.loadingMine" class="text-center py-12 text-ink-muted font-bold text-lg">
        Loading your quizzes...
      </div>

      <div v-else-if="quizStore.myQuizzes.length === 0" class="hb-card p-8 sm:p-12 text-center">
        <p class="text-xl sm:text-2xl font-extrabold text-ink mb-2">No custom quizzes yet</p>
        <p class="text-sm text-ink-muted mb-5">Build your first quiz or generate one with AI to unlock the Quiz Creator badge!</p>
        <router-link to="/quizzes/new" class="hb-btn-buzzer w-full sm:w-auto">
          <Plus class="w-4 h-4" :stroke-width="2.6" />
          <span>Create your first quiz</span>
        </router-link>
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-5">
        <div
          v-for="quiz in quizStore.myQuizzes"
          :key="quiz.id"
          class="hb-card p-4 sm:p-6 flex flex-col justify-between"
        >
          <div class="mb-4 sm:mb-5">
            <div class="flex items-start justify-between gap-2 mb-1.5">
              <h3 class="text-lg sm:text-xl font-extrabold text-ink">{{ quiz.title }}</h3>
              <span class="px-2.5 py-0.5 rounded-full text-[11px] font-extrabold bg-lavender text-grape shrink-0">
                {{ quiz.is_public ? 'Public' : 'Private' }}
              </span>
            </div>
            <p class="text-ink-muted text-xs sm:text-sm mb-3 line-clamp-2">{{ quiz.description || 'No description' }}</p>
            <div class="flex flex-wrap gap-1.5">
              <span class="px-2.5 py-0.5 rounded-full bg-lemon-soft text-ink text-xs font-extrabold">
                {{ quiz.category }}
              </span>
              <span class="px-2.5 py-0.5 rounded-full bg-sky-soft text-ink text-xs font-extrabold">
                {{ quiz.question_count }} Qs
              </span>
            </div>
          </div>

          <div class="space-y-2">
            <button @click="playQuiz(quiz.id)" class="w-full hb-btn-buzzer !py-2.5 text-sm">
              <Play class="w-4 h-4 fill-current" :stroke-width="2.4" />
              <span>Play</span>
            </button>
            <div class="grid grid-cols-2 gap-2">
              <router-link
                :to="`/quizzes/${quiz.id}/edit`"
                class="hb-btn-outline !py-2 !px-3 text-xs sm:text-sm"
              >
                <Pencil class="w-3.5 h-3.5" :stroke-width="2.4" />
                <span>Edit</span>
              </router-link>
              <button @click="handleDelete(quiz)" class="hb-btn-muted !py-2 !px-3 text-xs sm:text-sm hover:!bg-buzzer-soft hover:!text-buzzer-dark">
                <Trash2 class="w-3.5 h-3.5" :stroke-width="2.4" />
                <span>Delete</span>
              </button>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import {
  Plus,
  Globe,
  Pencil,
  SlidersHorizontal,
  Swords,
  Target,
  PartyPopper,
  Play,
  Trash2,
} from 'lucide-vue-next'
import { useQuizStore } from '../store/quizzes'
import { useGameStore } from '../store/game'
import { useNotificationStore } from '../store/notifications'

const router = useRouter()
const quizStore = useQuizStore()
const gameStore = useGameStore()
const notifications = useNotificationStore()

const activeTab = ref('browse')
const showMobileFilters = ref(false)

const hasActiveFilters = computed(() =>
  Boolean(quizStore.filters.q || quizStore.filters.category || quizStore.filters.difficulty)
)

onMounted(async () => {
  await Promise.all([
    quizStore.fetchCategories(),
    quizStore.fetchQuizzes(),
    quizStore.fetchMyQuizzes(),
  ])
})

const switchToMine = () => {
  activeTab.value = 'mine'
  quizStore.fetchMyQuizzes()
}

const playQuiz = (quizId) => {
  router.push(`/matchmaking/${quizId}`)
}

const playSolo = (quizId) => {
  gameStore.startSolo(quizId)
}

const hostParty = (quizId) => {
  router.push(`/lobby?quizId=${quizId}&autocreate=1`)
}

const handleDelete = async (quiz) => {
  if (!confirm(`Delete "${quiz.title}"? This cannot be undone.`)) return
  try {
    await quizStore.deleteQuiz(quiz.id)
    notifications.success('Quiz deleted')
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Failed to delete quiz')
  }
}
</script>
