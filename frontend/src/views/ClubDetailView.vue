<template>
  <div class="hb-page max-w-5xl">
    <div>
      <router-link to="/clubs" class="inline-flex items-center gap-1.5 text-sm font-bold text-grape hover:underline py-1">
        <ArrowLeft class="w-4 h-4" :stroke-width="2.4" />
        <span>Back to Clubs</span>
      </router-link>
    </div>

    <div v-if="clubsStore.loading && !club" class="text-center py-14 text-ink-muted font-bold text-lg">
      Loading club...
    </div>

    <div v-else-if="club" class="space-y-5 sm:space-y-6">
      <!-- Club Grape Header -->
      <div class="bg-grape rounded-3xl p-5 sm:p-8 text-white shadow-[0_6px_0_#261162] space-y-4">
        <div class="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-4">
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2 mb-2">
              <h1 class="text-2xl sm:text-4xl font-extrabold leading-tight">{{ club.name }}</h1>
              <span class="px-2.5 py-0.5 rounded-full text-[11px] font-extrabold uppercase bg-white/15 text-white">
                {{ club.visibility }}
              </span>
              <span v-if="club.user_role" class="px-2.5 py-0.5 rounded-full text-[11px] font-extrabold uppercase bg-lemon text-ink">
                {{ club.user_role }}
              </span>
            </div>
            <p class="text-sm sm:text-base text-white/85 max-w-2xl">{{ club.description || 'No description provided.' }}</p>
          </div>

          <div class="flex flex-wrap gap-2 shrink-0">
            <button v-if="!club.is_member && club.visibility === 'public'" @click="handleJoin" class="w-full sm:w-auto hb-btn-mint text-sm">
              Join club
            </button>
            <button v-if="club.is_member && club.user_role !== 'owner'" @click="handleLeave" class="w-full sm:w-auto hb-btn-outline !py-2 !px-4 text-sm">
              Leave club
            </button>
            <button v-if="club.user_role === 'owner'" @click="handleDelete" class="w-full sm:w-auto hb-btn-buzzer !py-2 !px-4 text-sm">
              Delete club
            </button>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-3 text-xs sm:text-sm font-bold pt-2 border-t border-white/15">
          <span class="inline-flex items-center gap-1.5">
            <Users class="w-4 h-4" :stroke-width="2.4" />
            <span>{{ club.member_count }} members</span>
          </span>
          <span v-if="club.invite_code" class="flex items-center gap-2">
            <span class="text-white/75">Code:</span>
            <code class="px-2.5 py-1 rounded-xl bg-white text-ink font-extrabold tracking-widest">
              {{ club.invite_code }}
            </code>
            <button @click="copyInviteCode" class="hb-btn-lemon !py-1.5 !px-3 !min-h-[34px] text-xs">
              <Copy class="w-3.5 h-3.5" :stroke-width="2.5" />
              <span>Copy</span>
            </button>
          </span>
        </div>
      </div>

      <!-- Scrollable Mobile Tabs -->
      <div class="flex gap-2 overflow-x-auto no-scrollbar pb-1">
        <button @click="activeTab = 'members'" :class="activeTab === 'members' ? 'hb-tab-active' : 'hb-tab-idle'" class="text-xs sm:text-sm">
          <Users class="w-4 h-4" :stroke-width="2.4" />
          <span>Members ({{ clubsStore.members.length }})</span>
        </button>
        <button @click="activeTab = 'leaderboard'" :class="activeTab === 'leaderboard' ? 'hb-tab-active' : 'hb-tab-idle'" class="text-xs sm:text-sm">
          <Trophy class="w-4 h-4" :stroke-width="2.4" />
          <span>Leaderboard</span>
        </button>
        <button @click="activeTab = 'quizzes'" :class="activeTab === 'quizzes' ? 'hb-tab-active' : 'hb-tab-idle'" class="text-xs sm:text-sm">
          <BookOpen class="w-4 h-4" :stroke-width="2.4" />
          <span>Quizzes ({{ clubsStore.clubQuizzes.length }})</span>
        </button>
      </div>

      <!-- Members -->
      <div v-if="activeTab === 'members'" class="hb-card p-4 sm:p-5 space-y-2.5 sm:space-y-3">
        <div
          v-for="member in clubsStore.members"
          :key="member.user_id"
          class="p-3.5 sm:p-4 rounded-2xl bg-lavender-soft flex flex-col sm:flex-row sm:items-center justify-between gap-3"
        >
          <router-link :to="`/users/${member.user_id}`" class="flex items-center gap-3 group min-w-0">
            <UserAvatar :avatar="member.avatar" :username="member.username" size="md" />
            <div class="min-w-0">
              <p class="font-extrabold text-ink group-hover:text-grape transition flex items-center gap-1.5 flex-wrap">
                <span class="truncate">{{ member.username }}</span>
                <span class="px-2 py-0.5 rounded-full text-[10px] uppercase bg-lemon text-ink font-extrabold">
                  {{ member.role }}
                </span>
              </p>
              <p class="text-xs font-semibold text-ink-muted">Level {{ member.level }}</p>
            </div>
          </router-link>

          <div v-if="(club.user_role === 'owner' && member.role !== 'owner') || canKick(member)" class="flex items-center gap-2 w-full sm:w-auto">
            <button
              v-if="club.user_role === 'owner' && member.role !== 'owner'"
              @click="toggleRole(member)"
              class="flex-1 sm:flex-initial hb-btn-outline !py-2 !px-3 !min-h-[38px] text-xs"
            >
              {{ member.role === 'admin' ? 'Demote' : 'Make admin' }}
            </button>
            <button
              v-if="canKick(member)"
              @click="kickMember(member)"
              class="flex-1 sm:flex-initial hb-btn-muted !py-2 !px-3 !min-h-[38px] text-xs hover:!bg-buzzer-soft hover:!text-buzzer-dark"
            >
              Remove
            </button>
          </div>
        </div>
      </div>

      <!-- Club Leaderboard -->
      <div v-else-if="activeTab === 'leaderboard'" class="hb-card p-4 sm:p-5 space-y-2.5 sm:space-y-3">
        <div v-if="clubsStore.clubLeaderboard.length === 0" class="text-center py-10 text-ink-muted font-bold text-sm sm:text-base">
          No scores yet — play a match to get on the board!
        </div>
        <div
          v-for="(player, idx) in clubsStore.clubLeaderboard"
          :key="player.user_id"
          class="px-3.5 sm:px-4 py-3 sm:py-3.5 rounded-2xl flex items-center justify-between gap-2"
          :class="idx === 0 ? 'bg-lemon text-ink shadow-[0_3px_0_#C99E10]' : 'bg-lavender-soft text-ink'"
        >
          <router-link :to="`/users/${player.user_id}`" class="flex items-center gap-2.5 sm:gap-3 group min-w-0">
            <span class="font-extrabold w-6 text-center shrink-0">{{ idx + 1 }}</span>
            <UserAvatar :avatar="player.avatar" :username="player.username" size="sm" />
            <div class="min-w-0">
              <p class="text-sm sm:text-base font-extrabold group-hover:text-grape truncate">{{ player.username }}</p>
              <p class="text-[11px] sm:text-xs font-semibold text-ink-muted truncate">Lvl {{ player.level }} • {{ player.rank }}</p>
            </div>
          </router-link>
          <div class="flex items-center gap-4 sm:gap-5 text-right shrink-0">
            <div>
              <p class="text-[10px] sm:text-[11px] font-bold uppercase text-ink-muted">XP</p>
              <p class="text-sm sm:text-base font-extrabold">{{ player.xp?.toLocaleString() }}</p>
            </div>
            <div>
              <p class="text-[10px] sm:text-[11px] font-bold uppercase text-ink-muted">Wins</p>
              <p class="text-sm sm:text-base font-extrabold text-mint-dark">{{ player.total_wins || 0 }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Club Quizzes -->
      <div v-else class="space-y-4">
        <div v-if="club.is_member" class="grid grid-cols-1 sm:flex sm:justify-end gap-2.5">
          <button
            @click="openAIModal"
            class="w-full sm:w-auto hb-btn-lemon text-sm"
          >
            <Sparkles class="w-4 h-4" :stroke-width="2.5" />
            <span>Generate with AI</span>
          </button>
          <router-link :to="`/quizzes/new?clubId=${club.id}`" class="w-full sm:w-auto hb-btn-buzzer text-sm">
            <Plus class="w-4 h-4" :stroke-width="2.6" />
            <span>Create manually</span>
          </router-link>
        </div>

        <div v-if="clubsStore.clubQuizzes.length === 0" class="hb-card p-8 sm:p-10 text-center space-y-4">
          <div class="w-14 h-14 mx-auto rounded-2xl bg-lemon-soft text-grape flex items-center justify-center">
            <Sparkles class="w-7 h-7" :stroke-width="2.4" />
          </div>
          <div>
            <p class="text-lg sm:text-xl font-extrabold text-ink">No quizzes in {{ club.name }} yet</p>
            <p class="text-xs sm:text-sm text-ink-muted mt-1">
              Let AI spin up a custom deck tailored to your club in seconds!
            </p>
          </div>
          <button v-if="club.is_member" @click="openAIModal" class="w-full sm:w-auto hb-btn-buzzer text-sm">
            <Sparkles class="w-4 h-4" :stroke-width="2.5" />
            <span>Generate first club quiz with AI</span>
          </button>
        </div>

        <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div
            v-for="q in clubsStore.clubQuizzes"
            :key="q.id"
            class="hb-card p-4 sm:p-5 flex flex-col justify-between"
          >
            <div>
              <div class="flex flex-wrap items-center gap-1.5 mb-2">
                <span class="px-2.5 py-0.5 rounded-full text-xs bg-lemon-soft text-ink font-extrabold">
                  {{ q.category }}
                </span>
                <span class="px-2.5 py-0.5 rounded-full text-xs bg-sky-soft text-ink font-extrabold">
                  {{ q.question_count }} Qs
                </span>
                <span
                  v-if="q.ai_generated"
                  class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs bg-grape text-white font-extrabold"
                >
                  <Sparkles class="w-3 h-3" :stroke-width="2.5" />
                  <span>AI</span>
                </span>
              </div>
              <h3 class="text-lg sm:text-xl font-extrabold text-ink mb-1">{{ q.title }}</h3>
              <p class="text-xs sm:text-sm text-ink-muted mb-4 line-clamp-2">{{ q.description || 'Club trivia deck' }}</p>
            </div>

            <div class="space-y-2">
              <button @click="router.push(`/matchmaking/${q.id}`)" class="w-full hb-btn-buzzer !py-2.5 text-sm">
                <Swords class="w-4 h-4" :stroke-width="2.4" />
                <span>Play 1v1</span>
              </button>
              <div class="grid grid-cols-2 gap-2">
                <button @click="playClubSolo(q.id)" class="hb-btn-mint !py-2 !px-3 text-xs sm:text-sm">
                  <Target class="w-4 h-4" :stroke-width="2.4" />
                  <span>Solo</span>
                </button>
                <button @click="hostClubParty(q.id)" class="hb-btn-lemon !py-2 !px-3 text-xs sm:text-sm">
                  <PartyPopper class="w-4 h-4" :stroke-width="2.4" />
                  <span>Club Party</span>
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- In-Club AI Quiz Generator Modal (Bottom Sheet on Mobile) -->
    <div
      v-if="showAIModal && club"
      class="fixed inset-0 z-50 bg-ink/60 backdrop-blur-sm flex items-end sm:items-center justify-center sm:p-4"
      @click.self="closeAIModal"
    >
      <div class="bg-white rounded-t-3xl sm:rounded-3xl p-5 sm:p-7 pb-safe sm:pb-7 max-w-xl w-full shadow-2xl border-t-2 sm:border-2 border-ink max-h-[92dvh] overflow-y-auto space-y-4">
        <div class="sm:hidden w-12 h-1.5 bg-lavender-border rounded-full mx-auto"></div>

        <div class="flex items-start justify-between gap-3">
          <div>
            <span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-lemon text-ink text-[11px] font-extrabold uppercase mb-1">
              <Sparkles class="w-3 h-3" :stroke-width="2.6" />
              <span>AI Club Quiz Studio</span>
            </span>
            <h2 class="text-xl sm:text-2xl font-extrabold text-ink">
              Generate for {{ club.name }}
            </h2>
          </div>
          <button @click="closeAIModal" class="p-1.5 rounded-xl text-ink-muted hover:text-ink" aria-label="Close modal">
            <X class="w-5 h-5" :stroke-width="2.5" />
          </button>
        </div>

        <div v-if="aiError" class="p-3.5 rounded-2xl bg-buzzer text-ink text-xs sm:text-sm font-bold space-y-1">
          <p>{{ aiError }}</p>
          <router-link
            v-if="aiError.toLowerCase().includes('api key')"
            to="/profile"
            @click="closeAIModal"
            class="inline-block underline font-extrabold"
          >
            Add your encrypted API key in Profile →
          </router-link>
        </div>

        <!-- Step 2: Preview Generated Draft -->
        <div v-if="aiDraft" class="space-y-4">
          <div class="p-4 rounded-2xl bg-lavender-soft border border-lavender-border space-y-1.5">
            <div class="flex flex-wrap items-center gap-1.5">
              <span class="px-2.5 py-0.5 rounded-full bg-grape text-white text-[11px] font-extrabold">
                {{ aiDraft.provider_used }} • {{ aiDraft.model_used }}
              </span>
              <span class="px-2.5 py-0.5 rounded-full bg-lemon text-ink text-[11px] font-extrabold">
                {{ aiDraft.category }}
              </span>
              <span class="px-2.5 py-0.5 rounded-full bg-sky text-ink text-[11px] font-extrabold uppercase">
                {{ aiDraft.difficulty }}
              </span>
            </div>
            <h3 class="text-lg font-extrabold text-ink">{{ aiDraft.title }}</h3>
            <p class="text-xs sm:text-sm text-ink-muted">{{ aiDraft.description }}</p>
          </div>

          <div class="space-y-2.5 max-h-[38dvh] overflow-y-auto pr-1">
            <div
              v-for="(q, idx) in aiDraft.questions"
              :key="idx"
              class="p-3.5 rounded-2xl bg-white border border-lavender-border space-y-1.5"
            >
              <p class="text-sm font-extrabold text-ink">{{ idx + 1 }}. {{ q.text }}</p>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-1.5">
                <div
                  v-for="(opt, oIdx) in q.options"
                  :key="oIdx"
                  class="px-2.5 py-1.5 rounded-xl text-xs font-bold flex items-center justify-between"
                  :class="oIdx === q.correct ? 'bg-mint text-ink' : 'bg-lavender-soft text-ink-muted'"
                >
                  <span>{{ opt }}</span>
                  <Check v-if="oIdx === q.correct" class="w-3.5 h-3.5 shrink-0" :stroke-width="3" />
                </div>
              </div>
              <p v-if="q.explanation" class="text-[11px] text-ink-muted pt-1">
                <strong>Fun fact:</strong> {{ q.explanation }}
              </p>
            </div>
          </div>

          <div class="flex flex-col-reverse sm:flex-row gap-2.5 pt-1">
            <button type="button" @click="aiDraft = null" class="w-full sm:w-auto hb-btn-outline text-sm">
              Regenerate
            </button>
            <button
              type="button"
              @click="publishPreviewedDraft"
              :disabled="publishingDraft"
              class="w-full sm:flex-1 hb-btn-buzzer text-sm sm:text-base"
            >
              <Loader2 v-if="publishingDraft" class="w-4 h-4 animate-spin" :stroke-width="2.5" />
              <Check v-else class="w-4 h-4" :stroke-width="2.8" />
              <span>{{ publishingDraft ? 'Publishing...' : 'Publish to Club' }}</span>
            </button>
          </div>
        </div>

        <!-- Step 1: Configure AI Club Quiz (Topic OR Document Upload) -->
        <form v-else @submit.prevent="generateClubQuiz(true)" class="space-y-4">
          <!-- 2-Mode Switcher: From Topic vs From Document -->
          <div class="grid grid-cols-2 gap-2 p-1.5 rounded-2xl bg-lavender-soft border border-lavender-border">
            <button
              type="button"
              @click="aiSourceMode = 'topic'"
              class="py-2.5 px-3 rounded-xl font-extrabold text-xs sm:text-sm inline-flex items-center justify-center gap-1.5 transition"
              :class="aiSourceMode === 'topic'
                ? 'bg-grape text-white shadow-[0_3px_0_#261162]'
                : 'text-ink-muted hover:text-ink'"
            >
              <Sparkles class="w-4 h-4" :stroke-width="2.4" />
              <span>From Topic</span>
            </button>
            <button
              type="button"
              @click="aiSourceMode = 'document'"
              class="py-2.5 px-3 rounded-xl font-extrabold text-xs sm:text-sm inline-flex items-center justify-center gap-1.5 transition"
              :class="aiSourceMode === 'document'
                ? 'bg-grape text-white shadow-[0_3px_0_#261162]'
                : 'text-ink-muted hover:text-ink'"
            >
              <FileUp class="w-4 h-4" :stroke-width="2.4" />
              <span>Upload Document</span>
            </button>
          </div>

          <!-- Mode A: From Topic -->
          <template v-if="aiSourceMode === 'topic'">
            <div>
              <label class="block text-xs font-extrabold uppercase text-ink-muted mb-1">
                Topic (optional — defaults to club theme)
              </label>
              <input
                v-model="aiForm.topic"
                type="text"
                :placeholder="`e.g., ${club.name} challenge, 90s cinema, space...`"
                class="hb-input"
              />
            </div>

            <div>
              <label class="block text-xs font-extrabold uppercase text-ink-muted mb-1">
                Optional Club Notes / Reference Text
              </label>
              <textarea
                v-model="aiForm.source_text"
                rows="2"
                placeholder="Paste notes, study material, or club topics to base questions on..."
                class="hb-input"
              ></textarea>
            </div>
          </template>

          <!-- Mode B: From Document Upload -->
          <template v-else>
            <div>
              <label class="block text-xs font-extrabold uppercase text-ink-muted mb-1.5">
                Upload Study Guide, Slides, or Article *
              </label>

              <div
                v-if="!uploadedFile"
                @dragover.prevent="isDragging = true"
                @dragleave.prevent="isDragging = false"
                @drop.prevent="handleFileDrop"
                class="relative rounded-2xl border-2 border-dashed p-5 sm:p-6 text-center transition cursor-pointer"
                :class="isDragging
                  ? 'border-grape bg-lemon-soft/60'
                  : 'border-grape/40 bg-lavender-soft hover:border-grape'"
                @click="triggerFileInput"
              >
                <input
                  ref="fileInputRef"
                  type="file"
                  accept=".pdf,.docx,.txt,.md,.markdown,.csv,.json"
                  class="hidden"
                  @change="handleFileSelect"
                />
                <div class="w-12 h-12 mx-auto mb-2.5 rounded-2xl bg-white text-grape flex items-center justify-center shadow-sm">
                  <FileUp class="w-6 h-6" :stroke-width="2.4" />
                </div>
                <p class="text-sm font-extrabold text-ink">Tap to upload or drop a file here</p>
                <p class="text-xs font-medium text-ink-muted mt-1">
                  Supports PDF, DOCX, TXT, MD, CSV (max 10 MB)
                </p>
              </div>

              <div
                v-else
                class="p-3.5 rounded-2xl bg-mint-soft border-2 border-mint flex items-center justify-between gap-3"
              >
                <div class="flex items-center gap-3 min-w-0">
                  <div class="w-10 h-10 rounded-xl bg-mint text-ink flex items-center justify-center shrink-0">
                    <FileText class="w-5 h-5" :stroke-width="2.4" />
                  </div>
                  <div class="min-w-0">
                    <p class="text-sm font-extrabold text-ink truncate">{{ uploadedFile.name }}</p>
                    <p class="text-xs font-bold text-ink-muted">{{ formatFileSize(uploadedFile.size) }}</p>
                  </div>
                </div>
                <button
                  type="button"
                  @click="clearUploadedFile"
                  class="p-2 rounded-xl bg-white/80 hover:bg-white text-ink shrink-0"
                  aria-label="Remove file"
                >
                  <X class="w-4 h-4" :stroke-width="2.5" />
                </button>
              </div>
            </div>

            <div>
              <label class="block text-xs font-extrabold uppercase text-ink-muted mb-1">
                Optional Focus / Instructions
              </label>
              <input
                v-model="aiForm.topic"
                type="text"
                placeholder="e.g., Focus on Chapter 2 key terms and dates"
                class="hb-input"
              />
            </div>
          </template>

          <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
            <div>
              <label class="block text-xs font-extrabold uppercase text-ink-muted mb-1">AI Model</label>
              <select v-model="aiForm.modelChoice" class="hb-input !py-2.5">
                <option value="gemini:gemini-3.8-flash">Gemini 3.8 Flash</option>
                <option value="gemini:gemini-3.6-flash">Gemini 3.6 Flash</option>
                <option value="gemini:gemini-3.5-flash-lite">Gemini 3.5 Flash-Lite</option>
                <option value="openai:gpt-4o-mini">OpenAI GPT-4o mini</option>
                <option value="anthropic:claude-3-5-haiku-latest">Anthropic Haiku</option>
              </select>
            </div>
            <div>
              <label class="block text-xs font-extrabold uppercase text-ink-muted mb-1">Difficulty</label>
              <select v-model="aiForm.difficulty" class="hb-input !py-2.5">
                <option value="easy">Easy</option>
                <option value="medium">Medium</option>
                <option value="hard">Hard</option>
              </select>
            </div>
            <div>
              <label class="block text-xs font-extrabold uppercase text-ink-muted mb-1">Questions</label>
              <input v-model.number="aiForm.question_count" type="number" min="3" max="15" class="hb-input !py-2.5" />
            </div>
          </div>

          <label class="inline-flex items-center gap-2.5 text-xs sm:text-sm font-semibold text-ink cursor-pointer">
            <input v-model="aiForm.is_public" type="checkbox" class="w-5 h-5 rounded accent-grape" />
            <span>Also list publicly in Browse Quizzes</span>
          </label>

          <div class="flex flex-col sm:flex-row gap-2.5 pt-1">
            <button
              type="button"
              @click="generateClubQuiz(false)"
              :disabled="generatingAI || (aiSourceMode === 'document' && !uploadedFile)"
              class="w-full sm:flex-1 hb-btn-outline text-sm"
            >
              <Loader2 v-if="generatingAI && aiMode === 'preview'" class="w-4 h-4 animate-spin" :stroke-width="2.5" />
              <Eye v-else class="w-4 h-4" :stroke-width="2.4" />
              <span>{{ generatingAI && aiMode === 'preview' ? 'Generating...' : 'Preview first' }}</span>
            </button>
            <button
              type="submit"
              :disabled="generatingAI || (aiSourceMode === 'document' && !uploadedFile)"
              class="w-full sm:flex-1 hb-btn-buzzer text-sm"
            >
              <Loader2 v-if="generatingAI && aiMode === 'publish'" class="w-4 h-4 animate-spin" :stroke-width="2.5" />
              <Sparkles v-else class="w-4 h-4" :stroke-width="2.5" />
              <span>{{ generatingAI && aiMode === 'publish' ? 'Creating...' : 'Generate & Publish' }}</span>
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowLeft,
  Users,
  Copy,
  Trophy,
  BookOpen,
  Plus,
  Sparkles,
  Swords,
  Target,
  PartyPopper,
  X,
  Check,
  Loader2,
  Eye,
  FileUp,
  FileText,
} from 'lucide-vue-next'
import api from '../services/api'
import { useClubsStore } from '../store/clubs'
import { useAuthStore } from '../store/auth'
import { useGameStore } from '../store/game'
import { useNotificationStore } from '../store/notifications'
import UserAvatar from '../components/UserAvatar.vue'

const route = useRoute()
const router = useRouter()
const clubsStore = useClubsStore()
const authStore = useAuthStore()
const gameStore = useGameStore()
const notifications = useNotificationStore()

const activeTab = ref('members')
const clubId = computed(() => parseInt(route.params.id, 10))
const club = computed(() => clubsStore.currentClub)

// In-Club AI Quiz Generator state
const showAIModal = ref(false)
const aiSourceMode = ref('topic') // 'topic' | 'document'
const generatingAI = ref(false)
const publishingDraft = ref(false)
const aiMode = ref('publish')
const aiError = ref('')
const aiDraft = ref(null)
const uploadedFile = ref(null)
const fileInputRef = ref(null)
const isDragging = ref(false)
const aiForm = ref({
  topic: '',
  source_text: '',
  modelChoice: 'gemini:gemini-3.8-flash',
  difficulty: 'medium',
  question_count: 5,
  is_public: false,
})

onMounted(async () => {
  try {
    await clubsStore.fetchClubDetail(clubId.value)
  } catch {
    notifications.error('Club not found')
    router.push('/clubs')
  }
})

const openAIModal = () => {
  aiError.value = ''
  aiDraft.value = null
  showAIModal.value = true
}

const closeAIModal = () => {
  if (generatingAI.value || publishingDraft.value) return
  showAIModal.value = false
  aiDraft.value = null
  aiError.value = ''
}

const triggerFileInput = () => {
  fileInputRef.value?.click()
}

const handleFileSelect = (e) => {
  const file = e.target.files?.[0]
  if (file) {
    uploadedFile.value = file
    aiError.value = ''
  }
}

const handleFileDrop = (e) => {
  isDragging.value = false
  const file = e.dataTransfer?.files?.[0]
  if (file) {
    uploadedFile.value = file
    aiError.value = ''
  }
}

const clearUploadedFile = () => {
  uploadedFile.value = null
  if (fileInputRef.value) {
    fileInputRef.value.value = ''
  }
}

const formatFileSize = (bytes) => {
  if (!bytes) return '0 B'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

const generateClubQuiz = async (autoPublish) => {
  if (aiSourceMode.value === 'document' && !uploadedFile.value) {
    aiError.value = 'Please choose a PDF, DOCX, TXT, MD, or CSV document first.'
    return
  }

  generatingAI.value = true
  aiMode.value = autoPublish ? 'publish' : 'preview'
  aiError.value = ''

  try {
    const [provider, model] = (aiForm.value.modelChoice || 'gemini:gemini-3.8-flash').split(':')
    let res
    if (aiSourceMode.value === 'document') {
      const fd = new FormData()
      fd.append('file', uploadedFile.value)
      fd.append('topic', aiForm.value.topic.trim())
      fd.append('provider', provider)
      fd.append('model', model || '')
      fd.append('difficulty', aiForm.value.difficulty)
      fd.append('question_count', String(aiForm.value.question_count))
      fd.append('is_public', String(aiForm.value.is_public))
      fd.append('auto_publish', String(autoPublish))
      res = await api.clubs.generateQuizFromDocument(clubId.value, fd)
    } else {
      res = await api.clubs.generateQuiz(clubId.value, {
        topic: aiForm.value.topic.trim(),
        source_text: aiForm.value.source_text.trim(),
        provider,
        model: model || '',
        difficulty: aiForm.value.difficulty,
        question_count: aiForm.value.question_count,
        is_public: aiForm.value.is_public,
        auto_publish: autoPublish,
      })
    }

    if (res.data?.published) {
      notifications.success(`Created "${res.data.quiz?.title || 'AI Club Quiz'}" with ${res.data.model_used || 'AI'}!`)
      showAIModal.value = false
      aiForm.value.topic = ''
      aiForm.value.source_text = ''
      clearUploadedFile()
      await clubsStore.fetchClubDetail(clubId.value)
      activeTab.value = 'quizzes'
    } else if (res.data?.draft) {
      aiDraft.value = res.data.draft
    }
  } catch (err) {
    aiError.value = err.response?.data?.error || 'Failed to generate club quiz with AI'
  } finally {
    generatingAI.value = false
  }
}

const publishPreviewedDraft = async () => {
  if (!aiDraft.value) return
  publishingDraft.value = true
  aiError.value = ''
  try {
    await api.quizzes.create({
      title: aiDraft.value.title,
      description: aiDraft.value.description || '',
      category: aiDraft.value.category || 'General Knowledge',
      difficulty: aiDraft.value.difficulty || aiForm.value.difficulty,
      club_id: clubId.value,
      is_public: aiForm.value.is_public,
      ai_generated: true,
      source_prompt: aiDraft.value.source_prompt || aiForm.value.topic.trim(),
      questions: aiDraft.value.questions,
    })
    notifications.success(`Published "${aiDraft.value.title}" to ${club.value?.name}!`)
    showAIModal.value = false
    aiDraft.value = null
    aiForm.value.topic = ''
    aiForm.value.source_text = ''
    await clubsStore.fetchClubDetail(clubId.value)
    activeTab.value = 'quizzes'
  } catch (err) {
    aiError.value = err.response?.data?.error || 'Failed to publish club quiz'
  } finally {
    publishingDraft.value = false
  }
}

const playClubSolo = (quizId) => {
  gameStore.startSolo(quizId)
}

const hostClubParty = (quizId) => {
  router.push(`/lobby?quizId=${quizId}&clubId=${clubId.value}&autocreate=1`)
}

const canKick = (member) => {
  if (!club.value || member.user_id === authStore.user?.id) return false
  if (club.value.user_role === 'owner' && member.role !== 'owner') return true
  if (club.value.user_role === 'admin' && member.role === 'member') return true
  return false
}

const copyInviteCode = async () => {
  if (!club.value?.invite_code) return
  try {
    await navigator.clipboard.writeText(club.value.invite_code)
    notifications.success('Invite code copied!')
  } catch {
    notifications.error('Could not copy invite code')
  }
}

const handleJoin = async () => {
  try {
    await clubsStore.joinClub(clubId.value)
    await clubsStore.fetchClubDetail(clubId.value)
    notifications.success('Joined club!')
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Failed to join club')
  }
}

const handleLeave = async () => {
  if (!confirm('Leave this club?')) return
  try {
    await clubsStore.leaveClub(clubId.value)
    notifications.success('Left club')
    router.push('/clubs')
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Failed to leave club')
  }
}

const handleDelete = async () => {
  if (!confirm('Permanently delete this club?')) return
  try {
    await clubsStore.deleteClub(clubId.value)
    notifications.success('Club deleted')
    router.push('/clubs')
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Failed to delete club')
  }
}

const toggleRole = async (member) => {
  const newRole = member.role === 'admin' ? 'member' : 'admin'
  try {
    await api.clubs.updateMemberRole(clubId.value, member.user_id, newRole)
    notifications.success(`Updated ${member.username} to ${newRole}`)
    await clubsStore.fetchClubDetail(clubId.value)
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Failed to update role')
  }
}

const kickMember = async (member) => {
  if (!confirm(`Remove ${member.username} from the club?`)) return
  try {
    await api.clubs.removeMember(clubId.value, member.user_id)
    notifications.success(`Removed ${member.username}`)
    await clubsStore.fetchClubDetail(clubId.value)
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Failed to remove member')
  }
}
</script>
