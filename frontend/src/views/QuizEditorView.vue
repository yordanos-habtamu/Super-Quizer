<template>
  <div class="hb-page max-w-4xl">
    <!-- Header -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-2xl sm:text-4xl font-extrabold text-ink">
          {{ isEditMode ? 'Edit Quiz' : 'Create a Quiz' }}
        </h1>
        <p class="text-xs sm:text-base text-ink-muted mt-0.5">Write your own trivia questions or generate a starter deck with AI.</p>
      </div>
      <router-link to="/quizzes" class="hb-btn-outline !py-2 !px-3.5 text-xs sm:text-sm">
        <ArrowLeft class="w-4 h-4" :stroke-width="2.4" />
        <span>Back</span>
      </router-link>
    </div>

    <div v-if="loadingQuiz" class="text-center py-14 text-ink-muted font-bold text-lg">
      Loading quiz...
    </div>

    <form v-else @submit.prevent="handleSubmit" class="space-y-5 sm:space-y-6">
      <!-- AI Generator Card (Grape banner) -->
      <div class="bg-grape rounded-3xl p-4 sm:p-6 text-white shadow-[0_6px_0_#261162]">
        <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          <div>
            <h2 class="text-lg sm:text-xl font-extrabold text-lemon flex items-center gap-2">
              <Sparkles class="w-5 h-5" :stroke-width="2.4" />
              <span>Generate with AI</span>
            </h2>
            <p class="text-xs text-white/80 mt-0.5">
              Enter any topic or paste study notes — review &amp; edit below before publishing.
            </p>
          </div>
          <button
            type="button"
            @click="showAIPanel = !showAIPanel"
            class="w-full sm:w-auto hb-btn-lemon !py-2.5 !px-4 text-sm shrink-0"
          >
            <Sparkles class="w-4 h-4" :stroke-width="2.4" />
            <span>{{ showAIPanel ? 'Hide generator' : 'Open AI generator' }}</span>
          </button>
        </div>

        <div v-if="showAIPanel" class="mt-4 pt-4 border-t border-white/15 space-y-4">
          <!-- 2-Mode Switcher: From Topic vs Upload Document -->
          <div class="grid grid-cols-2 gap-2 p-1.5 rounded-2xl bg-white/10">
            <button
              type="button"
              @click="aiSourceMode = 'topic'"
              class="py-2.5 px-3 rounded-xl font-extrabold text-xs sm:text-sm inline-flex items-center justify-center gap-1.5 transition"
              :class="aiSourceMode === 'topic'
                ? 'bg-lemon text-ink shadow-[0_3px_0_#C99E10]'
                : 'text-white/85 hover:text-white'"
            >
              <Sparkles class="w-4 h-4" :stroke-width="2.4" />
              <span>From Topic</span>
            </button>
            <button
              type="button"
              @click="aiSourceMode = 'document'"
              class="py-2.5 px-3 rounded-xl font-extrabold text-xs sm:text-sm inline-flex items-center justify-center gap-1.5 transition"
              :class="aiSourceMode === 'document'
                ? 'bg-lemon text-ink shadow-[0_3px_0_#C99E10]'
                : 'text-white/85 hover:text-white'"
            >
              <FileUp class="w-4 h-4" :stroke-width="2.4" />
              <span>Upload Document</span>
            </button>
          </div>

          <!-- Mode A: From Topic -->
          <template v-if="aiSourceMode === 'topic'">
            <div class="grid grid-cols-1 md:grid-cols-3 gap-3.5">
              <div class="md:col-span-2">
                <label class="block text-xs font-extrabold uppercase text-lemon mb-1.5">Topic *</label>
                <input
                  v-model="aiForm.topic"
                  type="text"
                  placeholder="e.g., Ancient Rome, 90s Hip-Hop, Space"
                  class="hb-input"
                />
              </div>
              <div>
                <label class="block text-xs font-extrabold uppercase text-lemon mb-1.5">AI Model</label>
                <select v-model="aiForm.modelChoice" class="hb-input">
                  <option value="gemini:gemini-3.8-flash">Gemini 3.8 Flash</option>
                  <option value="gemini:gemini-3.6-flash">Gemini 3.6 Flash</option>
                  <option value="gemini:gemini-3.5-flash-lite">Gemini 3.5 Flash-Lite</option>
                  <option value="openai:gpt-4o-mini">OpenAI GPT-4o mini</option>
                  <option value="anthropic:claude-3-5-haiku-latest">Anthropic Haiku</option>
                </select>
              </div>
            </div>

            <div>
              <label class="block text-xs font-extrabold uppercase text-lemon mb-1.5">Optional Source Notes</label>
              <textarea
                v-model="aiForm.source_text"
                rows="2"
                placeholder="Paste notes or facts to turn into quiz questions..."
                class="hb-input"
              ></textarea>
            </div>
          </template>

          <!-- Mode B: From Document Upload -->
          <template v-else>
            <div class="grid grid-cols-1 md:grid-cols-3 gap-3.5">
              <div class="md:col-span-2">
                <label class="block text-xs font-extrabold uppercase text-lemon mb-1.5">Upload Document *</label>
                <div
                  v-if="!uploadedFile"
                  @dragover.prevent="isDragging = true"
                  @dragleave.prevent="isDragging = false"
                  @drop.prevent="handleFileDrop"
                  @click="triggerFileInput"
                  class="rounded-2xl border-2 border-dashed p-4 text-center cursor-pointer transition"
                  :class="isDragging
                    ? 'border-lemon bg-white/20'
                    : 'border-white/40 bg-white/10 hover:border-lemon'"
                >
                  <input
                    ref="fileInputRef"
                    type="file"
                    accept=".pdf,.docx,.txt,.md,.markdown,.csv,.json"
                    class="hidden"
                    @change="handleFileSelect"
                  />
                  <FileUp class="w-6 h-6 text-lemon mx-auto mb-1.5" :stroke-width="2.4" />
                  <p class="text-sm font-extrabold text-white">Tap or drop a file (PDF, DOCX, TXT, MD, CSV)</p>
                  <p class="text-xs text-white/75 mt-0.5">Up to 10 MB</p>
                </div>

                <div
                  v-else
                  class="p-3 rounded-2xl bg-white text-ink flex items-center justify-between gap-3"
                >
                  <div class="flex items-center gap-2.5 min-w-0">
                    <div class="w-9 h-9 rounded-xl bg-mint text-ink flex items-center justify-center shrink-0">
                      <FileText class="w-4 h-4" :stroke-width="2.4" />
                    </div>
                    <div class="min-w-0">
                      <p class="text-sm font-extrabold truncate">{{ uploadedFile.name }}</p>
                      <p class="text-xs font-semibold text-ink-muted">{{ formatFileSize(uploadedFile.size) }}</p>
                    </div>
                  </div>
                  <button type="button" @click="clearUploadedFile" class="p-1.5 rounded-xl bg-lavender-soft text-ink" aria-label="Remove file">
                    <X class="w-4 h-4" :stroke-width="2.5" />
                  </button>
                </div>
              </div>

              <div>
                <label class="block text-xs font-extrabold uppercase text-lemon mb-1.5">AI Model</label>
                <select v-model="aiForm.modelChoice" class="hb-input">
                  <option value="gemini:gemini-3.8-flash">Gemini 3.8 Flash</option>
                  <option value="gemini:gemini-3.6-flash">Gemini 3.6 Flash</option>
                  <option value="gemini:gemini-3.5-flash-lite">Gemini 3.5 Flash-Lite</option>
                  <option value="openai:gpt-4o-mini">OpenAI GPT-4o mini</option>
                  <option value="anthropic:claude-3-5-haiku-latest">Anthropic Haiku</option>
                </select>
              </div>
            </div>

            <div>
              <label class="block text-xs font-extrabold uppercase text-lemon mb-1.5">Optional Focus / Instructions</label>
              <input
                v-model="aiForm.topic"
                type="text"
                placeholder="e.g., Focus on Section 2 key concepts"
                class="hb-input"
              />
            </div>
          </template>

          <div class="grid grid-cols-2 gap-3.5">
            <div>
              <label class="block text-xs font-extrabold uppercase text-lemon mb-1.5">Questions (3–20)</label>
              <input v-model.number="aiForm.question_count" type="number" min="3" max="20" class="hb-input" />
            </div>
            <div>
              <label class="block text-xs font-extrabold uppercase text-lemon mb-1.5">Difficulty</label>
              <select v-model="aiForm.difficulty" class="hb-input">
                <option value="easy">Easy</option>
                <option value="medium">Medium</option>
                <option value="hard">Hard</option>
              </select>
            </div>
          </div>

          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <router-link to="/profile" class="text-xs text-lemon hover:underline font-bold">
              Manage your encrypted API keys in Profile →
            </router-link>
            <button
              type="button"
              @click="handleGenerateWithAI"
              :disabled="generatingAI || (aiSourceMode === 'topic' ? !aiForm.topic.trim() : !uploadedFile)"
              class="w-full sm:w-auto hb-btn-buzzer text-sm"
            >
              <Loader2 v-if="generatingAI" class="w-4 h-4 animate-spin" :stroke-width="2.5" />
              <Sparkles v-else class="w-4 h-4" :stroke-width="2.4" />
              <span>{{ generatingAI ? 'Generating...' : 'Generate draft' }}</span>
            </button>
          </div>
        </div>
      </div>

      <!-- Error Banner -->
      <div v-if="formError" class="p-4 rounded-2xl bg-buzzer text-ink font-bold text-sm shadow-[0_3px_0_#C92B63]">
        {{ formError }}
      </div>

      <!-- Quiz Metadata -->
      <div class="hb-card p-4 sm:p-6 space-y-4">
        <h2 class="text-lg sm:text-xl font-extrabold text-ink">Quiz details</h2>

        <div>
          <label class="block text-sm font-bold text-ink mb-1.5">Title *</label>
          <input
            v-model="form.title"
            type="text"
            required
            minlength="3"
            maxlength="200"
            placeholder="e.g., Space Exploration Challenge"
            class="hb-input"
          />
        </div>

        <div>
          <label class="block text-sm font-bold text-ink mb-1.5">Description</label>
          <textarea
            v-model="form.description"
            rows="2"
            maxlength="1000"
            placeholder="What is this quiz about?"
            class="hb-input"
          ></textarea>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3.5 sm:gap-4">
          <div>
            <label class="block text-sm font-bold text-ink mb-1.5">Category *</label>
            <input
              v-model="form.category"
              list="quiz-category-suggestions"
              required
              maxlength="50"
              placeholder="e.g., Science"
              class="hb-input"
            />
            <datalist id="quiz-category-suggestions">
              <option v-for="cat in suggestedCategories" :key="cat" :value="cat" />
            </datalist>
          </div>

          <div>
            <label class="block text-sm font-bold text-ink mb-1.5">Difficulty *</label>
            <select v-model="form.difficulty" required class="hb-input">
              <option value="easy">Easy</option>
              <option value="medium">Medium</option>
              <option value="hard">Hard</option>
            </select>
          </div>

          <div>
            <label class="block text-sm font-bold text-ink mb-1.5">Club (Optional)</label>
            <select v-model="form.club_id" class="hb-input">
              <option :value="null">None (General)</option>
              <option v-for="club in clubsStore.myClubs" :key="club.id" :value="club.id">
                {{ club.name }}
              </option>
            </select>
          </div>
        </div>

        <label class="inline-flex items-center gap-2.5 text-sm font-semibold text-ink cursor-pointer pt-1">
          <input v-model="form.is_public" type="checkbox" class="w-5 h-5 rounded accent-grape" />
          <span>List publicly in Browse Quizzes</span>
        </label>
      </div>

      <!-- Questions -->
      <div class="space-y-4">
        <div class="flex items-center justify-between gap-2">
          <h2 class="text-xl sm:text-2xl font-extrabold text-ink">Questions ({{ form.questions.length }})</h2>
          <button type="button" @click="addQuestion" class="hb-btn-mint !py-2 !px-3.5 text-xs sm:text-sm">
            <Plus class="w-4 h-4" :stroke-width="2.6" />
            <span>Add</span>
          </button>
        </div>

        <div
          v-for="(question, qIdx) in form.questions"
          :key="qIdx"
          class="hb-card p-4 sm:p-6 space-y-3.5 sm:space-y-4"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <span class="px-3 py-1 rounded-full bg-grape text-white text-xs font-extrabold">
              Q#{{ qIdx + 1 }}
            </span>
            <div class="flex items-center gap-1.5 sm:gap-2">
              <div class="flex items-center gap-1 text-xs font-bold text-ink-muted">
                <span>Pts:</span>
                <input
                  v-model.number="question.points"
                  type="number"
                  min="5"
                  max="100"
                  step="5"
                  class="w-14 px-2 py-1.5 bg-lavender-soft border border-lavender-border rounded-xl text-ink font-extrabold text-center text-sm"
                />
              </div>
              <button
                type="button"
                @click="moveQuestion(qIdx, -1)"
                :disabled="qIdx === 0"
                class="w-9 h-9 rounded-xl bg-lavender hover:bg-lavender-border disabled:opacity-30 text-ink flex items-center justify-center"
                aria-label="Move question up"
              >
                <ChevronUp class="w-4 h-4" :stroke-width="2.6" />
              </button>
              <button
                type="button"
                @click="moveQuestion(qIdx, 1)"
                :disabled="qIdx === form.questions.length - 1"
                class="w-9 h-9 rounded-xl bg-lavender hover:bg-lavender-border disabled:opacity-30 text-ink flex items-center justify-center"
                aria-label="Move question down"
              >
                <ChevronDown class="w-4 h-4" :stroke-width="2.6" />
              </button>
              <button
                type="button"
                @click="removeQuestion(qIdx)"
                :disabled="form.questions.length <= 1"
                class="w-9 h-9 rounded-xl bg-buzzer-soft hover:bg-buzzer text-buzzer-dark hover:text-ink disabled:opacity-30 flex items-center justify-center transition"
                aria-label="Remove question"
              >
                <Trash2 class="w-4 h-4" :stroke-width="2.4" />
              </button>
            </div>
          </div>

          <input
            v-model="question.text"
            type="text"
            required
            placeholder="Enter your question prompt..."
            class="hb-input font-bold"
          />

          <div class="space-y-2.5">
            <p class="text-[11px] sm:text-xs font-extrabold text-ink-muted uppercase tracking-wider">
              Options (tap radio for correct answer)
            </p>
            <div
              v-for="(_, oIdx) in question.options"
              :key="oIdx"
              class="flex items-center gap-2.5"
            >
              <input
                type="radio"
                :name="`correct-${qIdx}`"
                :value="oIdx"
                v-model="question.correct"
                class="w-5 h-5 accent-mint-dark shrink-0 cursor-pointer"
              />
              <input
                v-model="question.options[oIdx]"
                type="text"
                required
                :placeholder="`Option ${String.fromCharCode(65 + oIdx)}`"
                class="hb-input !py-2.5"
                :class="question.correct === oIdx ? '!border-mint-dark !bg-mint-soft/40' : ''"
              />
              <button
                v-if="question.options.length > 2"
                type="button"
                @click="removeOption(qIdx, oIdx)"
                class="w-9 h-9 shrink-0 rounded-xl text-ink-muted hover:text-buzzer-dark flex items-center justify-center"
                aria-label="Remove option"
              >
                <X class="w-4 h-4" :stroke-width="2.5" />
              </button>
            </div>
            <button
              v-if="question.options.length < 4"
              type="button"
              @click="question.options.push('')"
              class="inline-flex items-center gap-1 text-xs text-grape hover:underline font-extrabold py-1"
            >
              <Plus class="w-3.5 h-3.5" :stroke-width="2.6" />
              <span>Add option</span>
            </button>
          </div>

          <input
            v-model="question.explanation"
            type="text"
            placeholder="Optional explanation shown after answering..."
            class="hb-input !py-2.5"
          />
        </div>
      </div>

      <!-- Submit Footer -->
      <div class="flex flex-col sm:flex-row sm:items-center sm:justify-end gap-2.5 sm:gap-3 pt-2">
        <button type="button" @click="addQuestion" class="w-full sm:w-auto hb-btn-outline">
          <Plus class="w-4 h-4" :stroke-width="2.6" />
          <span>Add another question</span>
        </button>
        <button type="submit" :disabled="saving" class="w-full sm:w-auto hb-btn-buzzer px-8 text-base">
          {{ saving ? 'Saving...' : (isEditMode ? 'Save changes' : 'Publish quiz') }}
        </button>
      </div>
    </form>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowLeft,
  Sparkles,
  Loader2,
  Plus,
  ChevronUp,
  ChevronDown,
  Trash2,
  X,
  FileUp,
  FileText,
} from 'lucide-vue-next'
import api from '../services/api'
import { useClubsStore } from '../store/clubs'
import { useNotificationStore } from '../store/notifications'

const route = useRoute()
const router = useRouter()
const clubsStore = useClubsStore()
const notifications = useNotificationStore()

const isEditMode = computed(() => Boolean(route.params.id))
const loadingQuiz = ref(false)
const saving = ref(false)
const formError = ref('')
const showAIPanel = ref(route.query.ai === '1')
const aiSourceMode = ref('topic') // 'topic' | 'document'
const generatingAI = ref(false)
const uploadedFile = ref(null)
const fileInputRef = ref(null)
const isDragging = ref(false)

const aiForm = ref({
  topic: '',
  source_text: '',
  modelChoice: 'gemini:gemini-3.8-flash',
  difficulty: 'medium',
  question_count: 5,
})

const suggestedCategories = [
  'General Knowledge',
  'Science',
  'History',
  'Geography',
  'Mathematics',
  'Technology',
  'Sports',
  'Movies',
  'Music',
  'Literature',
]

const createBlankQuestion = () => ({
  text: '',
  options: ['', '', '', ''],
  correct: 0,
  points: 10,
  explanation: '',
})

const form = ref({
  title: '',
  description: '',
  category: 'General Knowledge',
  difficulty: 'medium',
  club_id: route.query.clubId ? parseInt(route.query.clubId, 10) : null,
  is_public: true,
  ai_generated: false,
  source_prompt: '',
  questions: [createBlankQuestion()],
})

const triggerFileInput = () => {
  fileInputRef.value?.click()
}

const handleFileSelect = (e) => {
  const file = e.target.files?.[0]
  if (file) {
    uploadedFile.value = file
    formError.value = ''
  }
}

const handleFileDrop = (e) => {
  isDragging.value = false
  const file = e.dataTransfer?.files?.[0]
  if (file) {
    uploadedFile.value = file
    formError.value = ''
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

const handleGenerateWithAI = async () => {
  if (aiSourceMode.value === 'topic' && !aiForm.value.topic.trim()) return
  if (aiSourceMode.value === 'document' && !uploadedFile.value) return

  generatingAI.value = true
  formError.value = ''
  try {
    const [provider, model] = (aiForm.value.modelChoice || 'gemini:gemini-3.8-flash').split(':')
    let res
    if (aiSourceMode.value === 'document') {
      const fd = new FormData()
      fd.append('file', uploadedFile.value)
      fd.append('topic', aiForm.value.topic.trim())
      fd.append('category', form.value.category || 'General Knowledge')
      fd.append('difficulty', aiForm.value.difficulty)
      fd.append('question_count', String(aiForm.value.question_count))
      fd.append('provider', provider)
      fd.append('model', model || '')
      res = await api.llm.generateQuizFromDocument(fd)
    } else {
      res = await api.llm.generateQuiz({
        topic: aiForm.value.topic.trim(),
        source_text: aiForm.value.source_text.trim(),
        category: form.value.category || 'General Knowledge',
        difficulty: aiForm.value.difficulty,
        question_count: aiForm.value.question_count,
        provider,
        model: model || '',
      })
    }
    const draft = res.data
    form.value.title = draft.title
    form.value.description = draft.description || ''
    form.value.category = draft.category || form.value.category
    form.value.difficulty = draft.difficulty || aiForm.value.difficulty
    form.value.ai_generated = true
    form.value.source_prompt = draft.source_prompt || aiForm.value.topic.trim()
    form.value.questions = (draft.questions || []).map((q) => ({
      text: q.text,
      options: [...q.options],
      correct: q.correct,
      points: q.points || 10,
      explanation: q.explanation || '',
    }))
    showAIPanel.value = false
    clearUploadedFile()
    notifications.success(`Generated ${form.value.questions.length} questions using ${draft.model_used || draft.provider_used}!`)
  } catch (err) {
    formError.value = err.response?.data?.error || 'AI quiz generation failed'
  } finally {
    generatingAI.value = false
  }
}

const addQuestion = () => {
  form.value.questions.push(createBlankQuestion())
}

const removeQuestion = (idx) => {
  if (form.value.questions.length > 1) {
    form.value.questions.splice(idx, 1)
  }
}

const moveQuestion = (idx, delta) => {
  const target = idx + delta
  if (target < 0 || target >= form.value.questions.length) return
  const list = form.value.questions
  ;[list[idx], list[target]] = [list[target], list[idx]]
}

const removeOption = (qIdx, oIdx) => {
  const q = form.value.questions[qIdx]
  if (q.options.length <= 2) return
  q.options.splice(oIdx, 1)
  if (q.correct >= q.options.length) {
    q.correct = 0
  }
}

onMounted(async () => {
  await clubsStore.fetchMyClubs()

  if (isEditMode.value) {
    loadingQuiz.value = true
    try {
      const res = await api.quizzes.getForManage(route.params.id)
      const q = res.data
      form.value = {
        title: q.title,
        description: q.description || '',
        category: q.category || 'General Knowledge',
        difficulty: q.difficulty || 'medium',
        club_id: q.club_id ?? null,
        is_public: q.is_public !== false,
        ai_generated: !!q.ai_generated,
        source_prompt: q.source_prompt || '',
        questions: (q.questions || []).map((item) => ({
          text: item.text,
          options: [...item.options],
          correct: item.correct,
          points: item.points || 10,
          explanation: item.explanation || '',
        })),
      }
    } catch (err) {
      notifications.error(err.response?.data?.error || 'Could not load quiz for editing')
      router.push('/quizzes')
    } finally {
      loadingQuiz.value = false
    }
  }
})

const handleSubmit = async () => {
  formError.value = ''
  saving.value = true

  try {
    const payload = {
      title: form.value.title,
      description: form.value.description,
      category: form.value.category,
      difficulty: form.value.difficulty,
      club_id: form.value.club_id || null,
      is_public: form.value.is_public,
      ai_generated: form.value.ai_generated,
      source_prompt: form.value.source_prompt,
      questions: form.value.questions.map((q, idx) => ({
        id: idx + 1,
        text: q.text,
        options: q.options,
        correct: q.correct,
        points: q.points || 10,
        explanation: q.explanation || '',
      })),
    }

    if (isEditMode.value) {
      await api.quizzes.update(route.params.id, payload)
      notifications.success('Quiz updated!')
    } else {
      await api.quizzes.create(payload)
      notifications.success('Quiz published!')
    }

    if (payload.club_id) {
      router.push(`/clubs/${payload.club_id}`)
    } else {
      router.push('/quizzes')
    }
  } catch (err) {
    formError.value = err.response?.data?.error || 'Failed to save quiz'
  } finally {
    saving.value = false
  }
}
</script>
