<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-ink/60 backdrop-blur-sm p-0 sm:p-4"
      @click.self="emit('close')"
    >
      <div
        class="w-full sm:max-w-xl max-h-[92dvh] overflow-y-auto bg-white rounded-t-3xl sm:rounded-3xl border-t sm:border border-lavender-border shadow-2xl p-5 sm:p-6 pb-safe space-y-4"
      >
        <!-- Header -->
        <div class="flex items-start justify-between gap-3">
          <div>
            <div class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-lavender text-grape text-[11px] font-extrabold uppercase tracking-wider mb-1">
              <Share2 class="w-3.5 h-3.5" :stroke-width="2.5" />
              <span>Post Studio</span>
            </div>
            <h2 class="text-xl sm:text-2xl font-extrabold text-ink">Share your match</h2>
            <p class="text-xs sm:text-sm text-ink-muted font-medium">
              Review and customize your graphic & caption. Nothing is posted until you approve.
            </p>
          </div>
          <button
            type="button"
            @click="emit('close')"
            class="p-2 rounded-xl bg-lavender-soft hover:bg-lavender text-ink shrink-0"
            aria-label="Close post studio"
          >
            <X class="w-5 h-5" :stroke-width="2.4" />
          </button>
        </div>

        <!-- Format Switcher -->
        <div class="grid grid-cols-2 gap-2 p-1 rounded-2xl bg-lavender-soft border border-lavender-border">
          <button
            type="button"
            @click="format = 'feed'"
            class="py-2 px-3 rounded-xl text-xs sm:text-sm font-extrabold flex items-center justify-center gap-1.5 transition-all"
            :class="format === 'feed' ? 'bg-grape text-white shadow-sm' : 'text-ink-muted hover:text-ink'"
          >
            <Square class="w-4 h-4" :stroke-width="2.4" />
            <span>Feed Post (1:1)</span>
          </button>
          <button
            type="button"
            @click="format = 'story'"
            class="py-2 px-3 rounded-xl text-xs sm:text-sm font-extrabold flex items-center justify-center gap-1.5 transition-all"
            :class="format === 'story' ? 'bg-grape text-white shadow-sm' : 'text-ink-muted hover:text-ink'"
          >
            <Smartphone class="w-4 h-4" :stroke-width="2.4" />
            <span>Story Card (9:16)</span>
          </button>
        </div>

        <!-- Live Graphic Preview -->
        <div class="rounded-2xl bg-lavender-soft border border-lavender-border p-3 flex items-center justify-center">
          <div v-if="rendering" class="py-16 flex flex-col items-center gap-2 text-ink-muted text-sm font-bold">
            <Loader2 class="w-6 h-6 animate-spin text-grape" :stroke-width="2.5" />
            <span>Generating post graphic...</span>
          </div>
          <img
            v-else-if="previewUrl"
            :src="previewUrl"
            alt="Generated quibble post preview"
            class="rounded-2xl shadow-md object-contain"
            :class="format === 'story' ? 'max-h-[340px] w-auto' : 'max-h-[300px] w-auto'"
          />
        </div>

        <!-- Privacy / Card Toggles -->
        <div v-if="hasOpponent || hasElo" class="flex flex-wrap gap-2">
          <label
            v-if="hasOpponent"
            class="inline-flex items-center gap-2 px-3 py-2 rounded-xl bg-lavender-soft border border-lavender-border text-xs font-bold text-ink cursor-pointer select-none"
          >
            <input v-model="showOpponent" type="checkbox" class="accent-grape w-4 h-4 rounded" />
            <span>Show opponent ({{ opponentName }})</span>
          </label>
          <label
            v-if="hasElo"
            class="inline-flex items-center gap-2 px-3 py-2 rounded-xl bg-lavender-soft border border-lavender-border text-xs font-bold text-ink cursor-pointer select-none"
          >
            <input v-model="showElo" type="checkbox" class="accent-grape w-4 h-4 rounded" />
            <span>Show ELO change</span>
          </label>
        </div>

        <!-- Editable Caption -->
        <div>
          <div class="flex items-center justify-between mb-1.5">
            <label class="text-xs font-extrabold uppercase tracking-wider text-ink-muted">
              Your caption (editable)
            </label>
            <button
              type="button"
              @click="copyCaption"
              class="inline-flex items-center gap-1 text-xs font-extrabold text-grape hover:underline"
            >
              <Check v-if="captionCopied" class="w-3.5 h-3.5 text-mint-dark" :stroke-width="2.8" />
              <Copy v-else class="w-3.5 h-3.5" :stroke-width="2.4" />
              <span>{{ captionCopied ? 'Copied!' : 'Copy caption' }}</span>
            </button>
          </div>
          <textarea
            v-model="caption"
            rows="3"
            maxlength="600"
            class="hb-input !py-2.5 text-sm leading-snug resize-none"
            placeholder="Write a caption for your Instagram or Facebook post..."
          ></textarea>
        </div>

        <!-- Status Feedback -->
        <div
          v-if="statusMessage"
          class="rounded-2xl bg-mint/20 border border-mint text-ink px-4 py-3 text-xs sm:text-sm font-bold flex items-start gap-2"
        >
          <CheckCircle2 class="w-4 h-4 text-mint-dark shrink-0 mt-0.5" :stroke-width="2.6" />
          <span>{{ statusMessage }}</span>
        </div>

        <!-- Explicit User Approval Actions -->
        <div class="space-y-2.5 pt-1">
          <!-- Native Mobile Share Sheet (Instagram & Facebook directly on phones) -->
          <button
            v-if="canNativeFileShare"
            type="button"
            @click="shareNative"
            :disabled="busy || !renderedFile"
            class="w-full hb-btn-buzzer text-sm sm:text-base"
          >
            <Share2 class="w-4 h-4" :stroke-width="2.5" />
            <span>Share directly to Instagram / Facebook</span>
          </button>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
            <!-- Instagram Flow -->
            <button
              type="button"
              @click="postToInstagram"
              :disabled="busy || !previewUrl"
              class="hb-btn text-white shadow-[0_4px_0_#A11B6D] hover:brightness-105 text-sm w-full"
              style="background: linear-gradient(135deg, #F58529 0%, #DD2A7B 55%, #8134AF 100%);"
            >
              <svg class="w-4 h-4 shrink-0" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
                <path d="M12 2.16c3.2 0 3.58.01 4.85.07 1.17.05 1.8.25 2.22.41.56.22.96.48 1.38.9.42.42.68.82.9 1.38.16.42.36 1.05.41 2.22.06 1.27.07 1.65.07 4.85s-.01 3.58-.07 4.85c-.05 1.17-.25 1.8-.41 2.22a3.7 3.7 0 0 1-.9 1.38 3.7 3.7 0 0 1-1.38.9c-.42.16-1.05.36-2.22.41-1.27.06-1.65.07-4.85.07s-3.58-.01-4.85-.07c-1.17-.05-1.8-.25-2.22-.41a3.7 3.7 0 0 1-1.38-.9 3.7 3.7 0 0 1-.9-1.38c-.16-.42-.36-1.05-.41-2.22C2.17 15.58 2.16 15.2 2.16 12s.01-3.58.07-4.85c.05-1.17.25-1.8.41-2.22.22-.56.48-.96.9-1.38.42-.42.82-.68 1.38-.9.42-.16 1.05-.36 2.22-.41 1.27-.06 1.65-.07 4.85-.07M12 0C8.74 0 8.33.01 7.05.07 5.78.13 4.9.33 4.14.63a5.88 5.88 0 0 0-2.13 1.38A5.88 5.88 0 0 0 .63 4.14C.33 4.9.13 5.78.07 7.05.01 8.33 0 8.74 0 12s.01 3.67.07 4.95c.06 1.27.26 2.15.56 2.91.3.79.72 1.46 1.38 2.13a5.88 5.88 0 0 0 2.13 1.38c.76.3 1.64.5 2.91.56C8.33 23.99 8.74 24 12 24s3.67-.01 4.95-.07c1.27-.06 2.15-.26 2.91-.56a5.88 5.88 0 0 0 2.13-1.38 5.88 5.88 0 0 0 1.38-2.13c.3-.76.5-1.64.56-2.91.06-1.28.07-1.69.07-4.95s-.01-3.67-.07-4.95c-.06-1.27-.26-2.15-.56-2.91a5.88 5.88 0 0 0-1.38-2.13A5.88 5.88 0 0 0 19.86.63C19.1.33 18.22.13 16.95.07 15.67.01 15.26 0 12 0zm0 5.84A6.16 6.16 0 1 0 18.16 12 6.16 6.16 0 0 0 12 5.84zm0 10.16A4 4 0 1 1 16 12a4 4 0 0 1-4 4zm6.41-11.85a1.44 1.44 0 1 0 1.44 1.44 1.44 1.44 0 0 0-1.44-1.44z"/>
              </svg>
              <span>Post to Instagram</span>
            </button>

            <!-- Facebook Flow -->
            <button
              type="button"
              @click="postToFacebook"
              :disabled="busy || !previewUrl"
              class="hb-btn bg-[#1877F2] text-white shadow-[0_4px_0_#0F56B3] hover:brightness-105 text-sm w-full"
            >
              <Loader2 v-if="busy === 'facebook'" class="w-4 h-4 animate-spin" :stroke-width="2.5" />
              <svg v-else class="w-4 h-4 shrink-0" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
                <path d="M24 12.07C24 5.41 18.63 0 12 0S0 5.41 0 12.07C0 18.1 4.39 23.1 10.13 24v-8.44H7.08v-3.49h3.05V9.41c0-3.02 1.79-4.69 4.53-4.69 1.31 0 2.68.24 2.68.24v2.96h-1.51c-1.49 0-1.95.93-1.95 1.89v2.26h3.33l-.53 3.49h-2.8V24C19.61 23.1 24 18.1 24 12.07z"/>
              </svg>
              <span>{{ busy === 'facebook' ? 'Preparing link...' : 'Post to Facebook' }}</span>
            </button>
          </div>

          <div class="flex items-center justify-between gap-2 pt-1">
            <button
              type="button"
              @click="downloadImage"
              :disabled="!previewUrl"
              class="inline-flex items-center gap-1.5 text-xs font-extrabold text-grape hover:underline py-1"
            >
              <Download class="w-3.5 h-3.5" :stroke-width="2.5" />
              <span>Download PNG only</span>
            </button>

            <button
              type="button"
              @click="emit('close')"
              class="text-xs font-extrabold text-ink-muted hover:text-ink py-1 px-2"
            >
              Not right now
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import {
  Share2,
  X,
  Square,
  Smartphone,
  Copy,
  Check,
  Download,
  Loader2,
  CheckCircle2,
} from 'lucide-vue-next'
import api from '../services/api'
import { renderShareCard } from '../utils/shareCardCanvas'
import { buildDefaultShareCaption } from '../utils/encouragement'

const props = defineProps({
  open: { type: Boolean, default: false },
  matchId: { type: [Number, String], default: 0 },
  outcome: { type: String, default: 'win' }, // win | loss | tie | solo
  username: { type: String, default: 'Player' },
  quizTitle: { type: String, default: 'quibble Trivia' },
  category: { type: String, default: '' },
  score: { type: Number, default: 0 },
  accuracy: { type: Number, default: 0 },
  correctCount: { type: Number, default: 0 },
  totalQuestions: { type: Number, default: 0 },
  xpEarned: { type: Number, default: 0 },
  eloDelta: { type: Number, default: 0 },
  opponentName: { type: String, default: '' },
  opponentScore: { type: Number, default: 0 },
  encouragement: { type: Object, default: null },
})

const emit = defineEmits(['close'])

const format = ref('feed')
const showOpponent = ref(true)
const showElo = ref(true)
const caption = ref('')
const captionTouched = ref(false)
const captionCopied = ref(false)
const rendering = ref(false)
const busy = ref('')
const statusMessage = ref('')
const previewUrl = ref('')
const renderedFile = ref(null)
const renderedFilename = ref('quibble-match-feed.png')

const hasOpponent = computed(() => props.outcome !== 'solo' && Boolean(props.opponentName))
const hasElo = computed(() => Number(props.eloDelta) !== 0)
const canNativeFileShare = computed(() => {
  if (typeof navigator === 'undefined' || typeof navigator.share !== 'function') return false
  if (!renderedFile.value) return false
  if (typeof navigator.canShare === 'function') {
    try {
      return navigator.canShare({ files: [renderedFile.value] })
    } catch {
      return false
    }
  }
  return false
})

const generateCaption = () => {
  caption.value = buildDefaultShareCaption({
    outcome: props.outcome,
    quizTitle: props.quizTitle,
    score: props.score,
    accuracy: props.accuracy,
    correctCount: props.correctCount,
    totalQuestions: props.totalQuestions,
    opponentName: props.opponentName,
    opponentScore: props.opponentScore,
    showOpponent: showOpponent.value,
    xpEarned: props.xpEarned,
    encouragement: props.encouragement,
  })
}

const rebuildPreview = async () => {
  if (!props.open) return
  rendering.value = true
  try {
    const result = await renderShareCard({
      format: format.value,
      outcome: props.outcome,
      username: props.username,
      quizTitle: props.quizTitle || 'quibble Trivia',
      category: props.category,
      score: props.score,
      accuracy: props.accuracy,
      correctCount: props.correctCount,
      totalQuestions: props.totalQuestions,
      xpEarned: props.xpEarned,
      eloDelta: props.eloDelta,
      opponentName: props.opponentName,
      opponentScore: props.opponentScore,
      showOpponent: showOpponent.value,
      showElo: showElo.value,
      encouragementLine: props.encouragement?.subtitle || props.encouragement?.title || '',
    })
    previewUrl.value = result.dataUrl
    renderedFile.value = result.file
    renderedFilename.value = result.filename
  } finally {
    rendering.value = false
  }
}

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      statusMessage.value = ''
      captionTouched.value = false
      generateCaption()
      rebuildPreview()
    }
  }
)

watch([format, showOpponent, showElo], () => {
  if (!captionTouched.value) {
    generateCaption()
  }
  rebuildPreview()
})

watch(caption, () => {
  if (props.open) {
    captionTouched.value = true
  }
})

const copyCaption = async () => {
  try {
    await navigator.clipboard.writeText(caption.value)
    captionCopied.value = true
    setTimeout(() => {
      captionCopied.value = false
    }, 2000)
    return true
  } catch {
    return false
  }
}

const downloadImage = () => {
  if (!previewUrl.value) return
  const link = document.createElement('a')
  link.href = previewUrl.value
  link.download = renderedFilename.value
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
}

const persistShareRecord = async (platform) => {
  try {
    const res = await api.matches.createShare(props.matchId || 0, {
      platform,
      outcome: props.outcome,
      quiz_title: props.quizTitle || 'quibble Trivia',
      category: props.category || '',
      score: props.score,
      accuracy: props.accuracy,
      correct_count: props.correctCount,
      total_questions: props.totalQuestions,
      xp_earned: props.xpEarned,
      elo_delta: props.eloDelta,
      opponent_name: props.opponentName || '',
      opponent_score: props.opponentScore || 0,
      caption: caption.value,
      show_opponent: showOpponent.value,
      show_elo: showElo.value,
    })
    return res.data?.share_url || window.location.origin
  } catch {
    return window.location.origin
  }
}

const shareNative = async () => {
  if (!renderedFile.value) return
  busy.value = 'native'
  statusMessage.value = ''
  try {
    await navigator.share({
      title: `quibble — ${props.quizTitle || 'Trivia Match'}`,
      text: caption.value,
      files: [renderedFile.value],
    })
    await persistShareRecord('native')
    statusMessage.value = 'Shared! Thanks for spreading the quibble fun.'
  } catch (err) {
    if (err?.name !== 'AbortError') {
      downloadImage()
      await copyCaption()
      statusMessage.value = 'Image saved and caption copied — ready to upload to Instagram or Facebook!'
    }
  } finally {
    busy.value = ''
  }
}

const postToInstagram = async () => {
  busy.value = 'instagram'
  statusMessage.value = ''
  try {
    downloadImage()
    const copied = await copyCaption()
    await persistShareRecord('instagram')
    statusMessage.value = copied
      ? 'Graphic saved & caption copied! Open Instagram, pick the saved image from your gallery, and paste your caption.'
      : 'Graphic saved! Open Instagram and upload the downloaded quibble card.'
  } finally {
    busy.value = ''
  }
}

const postToFacebook = async () => {
  busy.value = 'facebook'
  statusMessage.value = ''
  try {
    const shareUrl = await persistShareRecord('facebook')
    const copied = await copyCaption()
    const fbDialogUrl = `https://www.facebook.com/sharer/sharer.php?u=${encodeURIComponent(shareUrl)}&quote=${encodeURIComponent(caption.value)}`
    window.open(fbDialogUrl, '_blank', 'noopener,noreferrer,width=640,height=640')
    statusMessage.value = copied
      ? 'Facebook composer opened with your match card link (and caption copied to clipboard!).'
      : 'Facebook composer opened with your match card link!'
  } finally {
    busy.value = ''
  }
}
</script>
