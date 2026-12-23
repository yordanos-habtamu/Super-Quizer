<template>
  <div class="hb-page max-w-7xl">
    <!-- Admin Header Banner -->
    <div class="bg-grape rounded-3xl p-5 sm:p-7 text-white shadow-[0_6px_0_#261162] flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4">
      <div class="min-w-0">
        <div class="flex flex-wrap items-center gap-2 mb-2">
          <span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-lemon text-ink text-xs font-extrabold uppercase tracking-wider">
            <ShieldCheck class="w-3.5 h-3.5" :stroke-width="2.6" />
            <span>Platform Admin</span>
          </span>
          <span
            class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-extrabold"
            :class="autoRefresh ? 'bg-mint text-ink' : 'bg-white/15 text-white'"
          >
            <span class="w-2 h-2 rounded-full" :class="autoRefresh ? 'bg-ink animate-pulse' : 'bg-white/60'"></span>
            <span>{{ autoRefresh ? 'Live (5s)' : 'Paused' }}</span>
          </span>
          <span v-if="overview?.system?.active_season" class="px-2.5 py-1 rounded-full bg-white/15 text-white text-xs font-bold">
            {{ overview.system.active_season }}
          </span>
        </div>
        <h1 class="text-2xl sm:text-4xl font-extrabold tracking-tight">Admin Control Center</h1>
        <p class="text-white/80 text-xs sm:text-base font-medium mt-1">
          Live quizzes in progress, platform analytics, users, and AI/system status.
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-2.5 shrink-0">
        <button
          @click="toggleAutoRefresh"
          class="hb-btn bg-white/15 hover:bg-white/25 text-white border border-white/25 !py-2.5 text-xs sm:text-sm"
        >
          <Radio class="w-4 h-4" :stroke-width="2.4" />
          <span>{{ autoRefresh ? 'Pause live' : 'Resume live' }}</span>
        </button>
        <button
          @click="refreshAll"
          :disabled="loading"
          class="hb-btn-lemon !py-2.5 text-xs sm:text-sm"
        >
          <RefreshCw class="w-4 h-4" :class="{ 'animate-spin': loading }" :stroke-width="2.5" />
          <span>Refresh</span>
        </button>
      </div>
    </div>

    <!-- Navigation Tabs -->
    <div class="flex gap-2 overflow-x-auto no-scrollbar pb-1">
      <button @click="activeTab = 'live'" :class="activeTab === 'live' ? 'hb-tab-active' : 'hb-tab-idle'" class="text-xs sm:text-sm">
        <Activity class="w-4 h-4" :stroke-width="2.4" />
        <span>Live &amp; Overview</span>
        <span
          v-if="(overview?.kpis?.live_matches_count || 0) + (overview?.kpis?.active_lobbies_count || 0) > 0"
          class="px-1.5 py-0.5 rounded-full bg-buzzer text-ink text-[11px] font-extrabold"
        >
          {{ (overview?.kpis?.live_matches_count || 0) + (overview?.kpis?.active_lobbies_count || 0) }}
        </span>
      </button>
      <button @click="activeTab = 'analytics'" :class="activeTab === 'analytics' ? 'hb-tab-active' : 'hb-tab-idle'" class="text-xs sm:text-sm">
        <BarChart3 class="w-4 h-4" :stroke-width="2.4" />
        <span>Analytics</span>
      </button>
      <button @click="switchToUsers" :class="activeTab === 'users' ? 'hb-tab-active' : 'hb-tab-idle'" class="text-xs sm:text-sm">
        <Users class="w-4 h-4" :stroke-width="2.4" />
        <span>Users ({{ overview?.kpis?.total_users || 0 }})</span>
      </button>
      <button @click="switchToContent" :class="activeTab === 'content' ? 'hb-tab-active' : 'hb-tab-idle'" class="text-xs sm:text-sm">
        <BookOpen class="w-4 h-4" :stroke-width="2.4" />
        <span>Quizzes &amp; Clubs</span>
      </button>
    </div>

    <div v-if="loading && !overview" class="text-center py-16 text-ink-muted font-bold text-lg">
      Loading platform metrics...
    </div>

    <!-- TAB 1: LIVE & OVERVIEW -->
    <template v-else-if="activeTab === 'live' && overview">
      <!-- Real-Time Pulse KPIs -->
      <div class="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4">
        <div class="p-4 sm:p-5 rounded-2xl sm:rounded-3xl bg-mint text-ink shadow-[0_4px_0_#199F75]">
          <p class="inline-flex items-center gap-1.5 text-[11px] sm:text-xs font-extrabold uppercase">
            <Wifi class="w-3.5 h-3.5" :stroke-width="2.6" />
            <span>Online Now</span>
          </p>
          <p class="text-3xl sm:text-4xl font-extrabold mt-1">{{ overview.kpis.online_users }}</p>
          <p class="text-xs font-bold opacity-80 mt-0.5">{{ overview.kpis.in_match_users }} currently playing</p>
        </div>

        <div class="p-4 sm:p-5 rounded-2xl sm:rounded-3xl bg-buzzer text-ink shadow-[0_4px_0_#C92B63]">
          <p class="inline-flex items-center gap-1.5 text-[11px] sm:text-xs font-extrabold uppercase">
            <Activity class="w-3.5 h-3.5" :stroke-width="2.6" />
            <span>Live Quizzes</span>
          </p>
          <p class="text-3xl sm:text-4xl font-extrabold mt-1">{{ overview.kpis.live_matches_count }}</p>
          <p class="text-xs font-bold opacity-85 mt-0.5">{{ overview.kpis.queued_players_count }} in queue</p>
        </div>

        <div class="p-4 sm:p-5 rounded-2xl sm:rounded-3xl bg-lemon text-ink shadow-[0_4px_0_#C99E10]">
          <p class="inline-flex items-center gap-1.5 text-[11px] sm:text-xs font-extrabold uppercase">
            <PartyPopper class="w-3.5 h-3.5" :stroke-width="2.6" />
            <span>Open Lobbies</span>
          </p>
          <p class="text-3xl sm:text-4xl font-extrabold mt-1">{{ overview.kpis.active_lobbies_count }}</p>
          <p class="text-xs font-bold opacity-80 mt-0.5">Waiting for host start</p>
        </div>

        <div class="p-4 sm:p-5 rounded-2xl sm:rounded-3xl bg-sky text-ink shadow-[0_4px_0_#1C8FC9]">
          <p class="inline-flex items-center gap-1.5 text-[11px] sm:text-xs font-extrabold uppercase">
            <Trophy class="w-3.5 h-3.5" :stroke-width="2.6" />
            <span>Matches (24h)</span>
          </p>
          <p class="text-3xl sm:text-4xl font-extrabold mt-1">{{ overview.kpis.matches_24h }}</p>
          <p class="text-xs font-bold opacity-80 mt-0.5">{{ overview.kpis.total_matches }} all-time</p>
        </div>
      </div>

      <!-- Secondary Platform Totals -->
      <div class="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4">
        <div class="hb-card p-4">
          <p class="text-[11px] font-extrabold uppercase text-ink-muted">Total Users</p>
          <p class="text-2xl sm:text-3xl font-extrabold text-ink mt-1">{{ overview.kpis.total_users }}</p>
          <p class="text-xs font-semibold text-mint-dark mt-0.5">+{{ overview.kpis.new_users_7d }} last 7 days</p>
        </div>
        <div class="hb-card p-4">
          <p class="text-[11px] font-extrabold uppercase text-ink-muted">Quiz Decks</p>
          <p class="text-2xl sm:text-3xl font-extrabold text-ink mt-1">{{ overview.kpis.total_quizzes }}</p>
          <p class="text-xs font-semibold text-grape mt-0.5">{{ overview.kpis.ai_quizzes }} AI-generated</p>
        </div>
        <div class="hb-card p-4">
          <p class="text-[11px] font-extrabold uppercase text-ink-muted">Platform Accuracy</p>
          <p class="text-2xl sm:text-3xl font-extrabold text-mint-dark mt-1">{{ overview.kpis.overall_accuracy }}%</p>
          <p class="text-xs font-semibold text-ink-muted mt-0.5">
            Avg speed {{ overview.kpis.avg_response_ms > 0 ? `${(overview.kpis.avg_response_ms / 1000).toFixed(1)}s` : '--' }}
          </p>
        </div>
        <div class="hb-card p-4">
          <p class="text-[11px] font-extrabold uppercase text-ink-muted">Clubs &amp; Admins</p>
          <p class="text-2xl sm:text-3xl font-extrabold text-ink mt-1">{{ overview.kpis.total_clubs }}</p>
          <p class="text-xs font-semibold text-ink-muted mt-0.5">{{ overview.kpis.admin_count }} platform admins</p>
        </div>
      </div>

      <!-- LIVE QUIZZES BEING HELD RIGHT NOW -->
      <div class="hb-card p-4 sm:p-6 space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h2 class="text-lg sm:text-2xl font-extrabold text-ink flex items-center gap-2">
            <Radio class="w-5 h-5 text-buzzer-dark" :stroke-width="2.5" />
            <span>Quizzes Happening Right Now ({{ overview.live.matches.length }})</span>
          </h2>
          <span class="text-xs font-bold text-ink-muted">
            Updated {{ lastUpdatedLabel }}
          </span>
        </div>

        <div v-if="overview.live.matches.length === 0" class="p-6 sm:p-8 rounded-2xl bg-lavender-soft text-center">
          <p class="text-base sm:text-lg font-extrabold text-ink">No live matches running at this second</p>
          <p class="text-xs sm:text-sm text-ink-muted mt-1">
            Start a Solo, 1v1, Bot, or Party match in another tab and watch it appear here live!
          </p>
        </div>

        <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-4">
          <div
            v-for="m in overview.live.matches"
            :key="m.match_id"
            class="p-4 sm:p-5 rounded-2xl bg-lavender-soft border-2 border-grape/25 space-y-3"
          >
            <div class="flex items-start justify-between gap-2">
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-1.5 mb-1">
                  <span class="px-2.5 py-0.5 rounded-full bg-buzzer text-ink text-[11px] font-extrabold uppercase">
                    {{ m.match_type }}
                  </span>
                  <span v-if="m.category" class="px-2.5 py-0.5 rounded-full bg-white text-grape text-[11px] font-extrabold">
                    {{ m.category }}
                  </span>
                  <span v-if="m.room_code" class="px-2 py-0.5 rounded-full bg-lemon text-ink text-[11px] font-extrabold">
                    Code: {{ m.room_code }}
                  </span>
                </div>
                <h3 class="text-base sm:text-lg font-extrabold text-ink truncate">{{ m.quiz_title }}</h3>
              </div>
              <span class="inline-flex items-center gap-1 text-xs font-extrabold text-ink-muted shrink-0">
                <Clock class="w-3.5 h-3.5" :stroke-width="2.4" />
                <span>{{ formatElapsed(m.elapsed_seconds) }}</span>
              </span>
            </div>

            <!-- Question Progress -->
            <div>
              <div class="flex justify-between text-xs font-bold text-ink-muted mb-1">
                <span>Question {{ Math.min(m.current_question, m.total_questions || 1) }} of {{ m.total_questions || '—' }}</span>
                <span class="uppercase text-grape font-extrabold">{{ m.status }}</span>
              </div>
              <div class="w-full h-2.5 bg-white rounded-full overflow-hidden border border-lavender-border">
                <div
                  class="h-full bg-grape rounded-full transition-all duration-300"
                  :style="{ width: `${matchProgressPercent(m)}%` }"
                ></div>
              </div>
            </div>

            <!-- Live Players -->
            <div class="flex flex-wrap gap-2">
              <div
                v-for="(p, idx) in m.players"
                :key="p.user_id"
                class="px-3 py-1.5 rounded-xl text-xs font-bold flex items-center gap-2"
                :class="idx === 0 ? 'bg-lemon text-ink' : 'bg-white text-ink border border-lavender-border'"
              >
                <span class="truncate max-w-[110px]">{{ p.username }}</span>
                <span class="font-extrabold text-grape">{{ p.score }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Open Party Lobbies & Active Matchmaking Queues -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-4 sm:gap-5">
        <!-- Open Party Lobbies -->
        <div class="hb-card p-4 sm:p-6 space-y-3.5">
          <h2 class="text-lg font-extrabold text-ink flex items-center gap-2">
            <PartyPopper class="w-5 h-5 text-grape" :stroke-width="2.4" />
            <span>Open Party Lobbies ({{ overview.live.lobbies.length }})</span>
          </h2>
          <div v-if="overview.live.lobbies.length === 0" class="p-5 rounded-2xl bg-lavender-soft text-center text-xs sm:text-sm font-semibold text-ink-muted">
            No party lobbies waiting right now.
          </div>
          <div v-else class="space-y-2.5">
            <div
              v-for="l in overview.live.lobbies"
              :key="l.code"
              class="p-3.5 rounded-2xl bg-lavender-soft flex items-center justify-between gap-3"
            >
              <div class="min-w-0">
                <p class="font-extrabold text-sm sm:text-base text-ink truncate">{{ l.quiz_title }}</p>
                <p class="text-xs font-semibold text-ink-muted">
                  Code <strong class="text-grape tracking-wider">{{ l.code }}</strong> • {{ l.players.length }}/{{ l.max_players }} players
                </p>
              </div>
              <span class="px-2.5 py-1 rounded-full bg-lemon text-ink text-xs font-extrabold shrink-0">
                Waiting
              </span>
            </div>
          </div>
        </div>

        <!-- Active Matchmaking Queues -->
        <div class="hb-card p-4 sm:p-6 space-y-3.5">
          <h2 class="text-lg font-extrabold text-ink flex items-center gap-2">
            <Layers class="w-5 h-5 text-grape" :stroke-width="2.4" />
            <span>Matchmaking Queues ({{ overview.live.queues.length }})</span>
          </h2>
          <div v-if="overview.live.queues.length === 0" class="p-5 rounded-2xl bg-lavender-soft text-center text-xs sm:text-sm font-semibold text-ink-muted">
            No players currently waiting in 1v1 queues.
          </div>
          <div v-else class="space-y-2.5">
            <div
              v-for="q in overview.live.queues"
              :key="q.quiz_id"
              class="p-3.5 rounded-2xl bg-lavender-soft flex items-center justify-between gap-3"
            >
              <div class="min-w-0">
                <p class="font-extrabold text-sm text-ink truncate">{{ q.quiz_title || `Quiz #${q.quiz_id}` }}</p>
                <p class="text-xs font-semibold text-ink-muted">Oldest wait: {{ q.oldest_wait_sec }}s</p>
              </div>
              <span class="px-3 py-1 rounded-full bg-sky text-ink text-xs font-extrabold shrink-0">
                {{ q.waiting_count }} waiting
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- System Health, AI Models & Recent Completed Matches -->
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 sm:gap-5">
        <!-- System & AI Configuration -->
        <div class="lg:col-span-5 hb-card p-4 sm:p-6 space-y-4">
          <h2 class="text-lg font-extrabold text-ink flex items-center gap-2">
            <Server class="w-5 h-5 text-grape" :stroke-width="2.4" />
            <span>System &amp; AI Health</span>
          </h2>

          <div class="grid grid-cols-2 gap-2.5">
            <div class="p-3 rounded-2xl bg-lavender-soft flex items-center justify-between">
              <span class="inline-flex items-center gap-1.5 text-xs font-extrabold text-ink">
                <Database class="w-4 h-4 text-grape" :stroke-width="2.4" />
                <span>Postgres</span>
              </span>
              <span
                class="px-2 py-0.5 rounded-full text-[11px] font-extrabold"
                :class="overview.system.postgres_ok ? 'bg-mint text-ink' : 'bg-buzzer text-ink'"
              >
                {{ overview.system.postgres_ok ? 'OK' : 'DOWN' }}
              </span>
            </div>

            <div class="p-3 rounded-2xl bg-lavender-soft flex items-center justify-between">
              <span class="inline-flex items-center gap-1.5 text-xs font-extrabold text-ink">
                <Server class="w-4 h-4 text-grape" :stroke-width="2.4" />
                <span>Redis</span>
              </span>
              <span
                class="px-2 py-0.5 rounded-full text-[11px] font-extrabold"
                :class="overview.system.redis_ok ? 'bg-mint text-ink' : 'bg-buzzer text-ink'"
              >
                {{ overview.system.redis_ok ? 'OK' : 'DOWN' }}
              </span>
            </div>
          </div>

          <div class="p-3 rounded-2xl bg-lavender-soft flex items-center justify-between text-xs font-bold">
            <span class="text-ink-muted">Server Uptime</span>
            <span class="font-extrabold text-ink">{{ formatUptime(overview.system.uptime_seconds) }}</span>
          </div>

          <!-- LLM Providers -->
          <div class="space-y-2 pt-1">
            <p class="text-xs font-extrabold uppercase text-ink-muted flex items-center gap-1.5">
              <Bot class="w-3.5 h-3.5 text-grape" :stroke-width="2.4" />
              <span>AI Providers &amp; Default Models</span>
            </p>
            <div
              v-for="p in overview.system.llm_providers"
              :key="p.provider"
              class="p-3 rounded-2xl bg-lavender-soft flex items-center justify-between gap-2"
            >
              <div class="min-w-0">
                <p class="text-xs font-extrabold uppercase text-ink">{{ p.provider }}</p>
                <p class="text-xs font-bold text-grape truncate">{{ p.default_model }}</p>
              </div>
              <div class="text-right shrink-0">
                <span
                  class="px-2 py-0.5 rounded-full text-[10px] font-extrabold"
                  :class="p.has_server_key ? 'bg-mint text-ink' : 'bg-lavender text-ink-muted'"
                >
                  {{ p.has_server_key ? 'Server Key' : 'BYOK Only' }}
                </span>
                <p class="text-[11px] font-semibold text-ink-muted mt-0.5">{{ p.user_keys }} user keys</p>
              </div>
            </div>
          </div>
        </div>

        <!-- Recent Completed Matches -->
        <div class="lg:col-span-7 hb-card p-4 sm:p-6 space-y-3.5">
          <h2 class="text-lg font-extrabold text-ink flex items-center gap-2">
            <Trophy class="w-5 h-5 text-grape" :stroke-width="2.4" />
            <span>Recent Completed Matches</span>
          </h2>

          <div v-if="overview.recent_matches.length === 0" class="p-6 rounded-2xl bg-lavender-soft text-center text-sm font-semibold text-ink-muted">
            No completed matches recorded yet.
          </div>

          <div v-else class="space-y-2.5">
            <div
              v-for="rm in overview.recent_matches"
              :key="rm.match_id"
              class="p-3.5 rounded-2xl bg-lavender-soft flex flex-col sm:flex-row sm:items-center justify-between gap-2"
            >
              <div class="min-w-0">
                <p class="text-sm font-extrabold text-ink truncate">{{ rm.quiz_title }}</p>
                <p class="text-xs font-semibold text-ink-muted">
                  {{ rm.category }} • {{ rm.match_type.toUpperCase() }} • {{ rm.player_count }} players
                </p>
              </div>
              <div class="flex items-center justify-between sm:justify-end gap-3 shrink-0">
                <span class="px-2.5 py-0.5 rounded-full bg-lemon text-ink text-xs font-extrabold">
                  Winner: {{ rm.winner }}
                </span>
                <span v-if="rm.completed_at" class="text-[11px] font-bold text-ink-muted">
                  {{ formatTimeAgo(rm.completed_at) }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- TAB 2: ANALYTICS -->
    <template v-else-if="activeTab === 'analytics' && overview">
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 sm:gap-5">
        <!-- 7-Day Activity Chart -->
        <div class="lg:col-span-7 hb-card p-4 sm:p-6 space-y-4">
          <h2 class="text-lg sm:text-xl font-extrabold text-ink flex items-center gap-2">
            <BarChart3 class="w-5 h-5 text-grape" :stroke-width="2.4" />
            <span>Matches Completed (Last 7 Days)</span>
          </h2>

          <div class="grid grid-cols-7 gap-2 items-end h-44 pt-4">
            <div
              v-for="d in overview.analytics.daily_matches"
              :key="d.date"
              class="flex flex-col items-center gap-1.5 h-full justify-end"
            >
              <span class="text-xs font-extrabold text-grape">{{ d.matches }}</span>
              <div class="w-full bg-lavender-soft rounded-xl flex items-end h-28 overflow-hidden p-1">
                <div
                  class="w-full rounded-lg bg-grape transition-all duration-500"
                  :style="{ height: `${dailyBarHeight(d.matches)}%` }"
                ></div>
              </div>
              <span class="text-[11px] font-bold text-ink-muted">{{ d.label }}</span>
            </div>
          </div>
        </div>

        <!-- Matches by Mode -->
        <div class="lg:col-span-5 hb-card p-4 sm:p-6 space-y-4">
          <h2 class="text-lg sm:text-xl font-extrabold text-ink">Matches by Mode</h2>
          <div v-if="overview.analytics.matches_by_type.length === 0" class="text-sm text-ink-muted font-semibold">
            No match mode data yet.
          </div>
          <div v-else class="space-y-3">
            <div
              v-for="mt in overview.analytics.matches_by_type"
              :key="mt.match_type"
              class="space-y-1.5"
            >
              <div class="flex justify-between text-xs font-extrabold">
                <span class="uppercase text-ink">{{ mt.match_type }}</span>
                <span class="text-grape">{{ mt.count }} matches</span>
              </div>
              <div class="w-full h-3 bg-lavender rounded-full overflow-hidden">
                <div
                  class="h-full rounded-full"
                  :class="modeBarColor(mt.match_type)"
                  :style="{ width: `${modeBarWidth(mt.count)}%` }"
                ></div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Category Performance & Top Quizzes -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-4 sm:gap-5">
        <div class="hb-card p-4 sm:p-6 space-y-3.5">
          <h2 class="text-lg sm:text-xl font-extrabold text-ink">Category Performance</h2>
          <div v-if="overview.analytics.category_breakdown.length === 0" class="text-sm text-ink-muted font-semibold">
            No category telemetry yet.
          </div>
          <div v-else class="space-y-3">
            <div
              v-for="cat in overview.analytics.category_breakdown"
              :key="cat.category"
              class="p-3.5 rounded-2xl bg-lavender-soft space-y-2"
            >
              <div class="flex justify-between text-sm font-extrabold">
                <span class="text-ink">{{ cat.category }}</span>
                <span class="text-xs text-ink-muted">{{ cat.matches_played }} matches • Avg {{ cat.avg_score }}</span>
              </div>
              <div class="w-full h-2.5 bg-white rounded-full overflow-hidden border border-lavender-border">
                <div class="h-full bg-mint rounded-full" :style="{ width: `${cat.accuracy}%` }"></div>
              </div>
              <p class="text-xs font-bold text-mint-dark">{{ cat.accuracy }}% accuracy</p>
            </div>
          </div>
        </div>

        <div class="hb-card p-4 sm:p-6 space-y-3.5">
          <h2 class="text-lg sm:text-xl font-extrabold text-ink">Most Played Quizzes</h2>
          <div class="space-y-2.5">
            <div
              v-for="(q, idx) in overview.analytics.top_quizzes"
              :key="q.quiz_id"
              class="p-3.5 rounded-2xl flex items-center justify-between gap-3"
              :class="idx === 0 ? 'bg-lemon text-ink shadow-[0_3px_0_#C99E10]' : 'bg-lavender-soft text-ink'"
            >
              <div class="min-w-0">
                <p class="font-extrabold text-sm truncate flex items-center gap-1.5">
                  <span class="truncate">{{ idx + 1 }}. {{ q.title }}</span>
                  <Sparkles v-if="q.ai_generated" class="w-3.5 h-3.5 text-grape shrink-0" :stroke-width="2.5" />
                </p>
                <p class="text-xs font-semibold text-ink-muted">{{ q.category }} • {{ q.difficulty }}</p>
              </div>
              <span class="px-2.5 py-1 rounded-full bg-white text-grape text-xs font-extrabold shrink-0">
                {{ q.plays }} plays
              </span>
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- TAB 3: USERS DIRECTORY & ROLE MANAGEMENT -->
    <template v-else-if="activeTab === 'users'">
      <div class="hb-card p-4 sm:p-6 space-y-4">
        <div class="flex flex-col sm:flex-row gap-2.5">
          <div class="relative flex-1">
            <Search class="w-4 h-4 text-ink-muted absolute left-3.5 top-1/2 -translate-y-1/2" :stroke-width="2.4" />
            <input
              v-model="userSearch"
              type="text"
              placeholder="Search users by username or email..."
              class="hb-input !pl-10"
              @keyup.enter="fetchUsers"
            />
          </div>
          <button @click="fetchUsers" class="w-full sm:w-auto hb-btn-grape text-sm shrink-0">
            Search
          </button>
        </div>

        <div v-if="loadingUsers" class="text-center py-10 text-ink-muted font-bold">Loading users...</div>

        <div v-else class="space-y-2.5">
          <div
            v-for="u in usersList"
            :key="u.id"
            class="p-3.5 sm:p-4 rounded-2xl bg-lavender-soft flex flex-col sm:flex-row sm:items-center justify-between gap-3"
          >
            <div class="flex items-center gap-3 min-w-0">
              <div class="relative shrink-0">
                <UserAvatar :avatar="u.avatar" :username="u.username" size="sm" />
                <span
                  class="absolute -bottom-0.5 -right-0.5 w-3 h-3 rounded-full border-2 border-white"
                  :class="u.online ? 'bg-mint' : 'bg-lavender-border'"
                ></span>
              </div>
              <div class="min-w-0">
                <p class="font-extrabold text-sm sm:text-base text-ink flex items-center gap-1.5 flex-wrap">
                  <span class="truncate">{{ u.username }}</span>
                  <span v-if="u.is_admin" class="px-2 py-0.5 rounded-full bg-grape text-white text-[10px] uppercase font-extrabold">
                    Admin
                  </span>
                  <span v-if="u.online" class="px-2 py-0.5 rounded-full bg-mint text-ink text-[10px] uppercase font-extrabold">
                    Online
                  </span>
                </p>
                <p class="text-xs font-semibold text-ink-muted truncate">
                  {{ u.email }} • Lvl {{ u.level }} • {{ u.elo_tier }} ({{ u.elo_rating }}) • {{ u.wins }}W / {{ u.matches_played }}M
                </p>
              </div>
            </div>

            <div class="flex items-center gap-2 shrink-0">
              <button
                v-if="u.id !== authStore.user?.id"
                @click="toggleAdmin(u)"
                class="w-full sm:w-auto !py-2 !px-3.5 !min-h-[38px] text-xs"
                :class="u.is_admin ? 'hb-btn-outline' : 'hb-btn-lemon'"
              >
                <ShieldCheck class="w-3.5 h-3.5" :stroke-width="2.4" />
                <span>{{ u.is_admin ? 'Revoke admin' : 'Make admin' }}</span>
              </button>
              <span v-else class="text-xs font-extrabold text-grape px-2">You</span>
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- TAB 4: QUIZZES & CLUBS -->
    <template v-else-if="activeTab === 'content'">
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 sm:gap-5">
        <!-- All Quizzes Moderation -->
        <div class="lg:col-span-7 hb-card p-4 sm:p-6 space-y-4">
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2.5">
            <h2 class="text-lg sm:text-xl font-extrabold text-ink flex items-center gap-2">
              <BookOpen class="w-5 h-5 text-grape" :stroke-width="2.4" />
              <span>All Quizzes ({{ quizzesList.length }})</span>
            </h2>
            <div class="flex gap-2">
              <input
                v-model="quizSearch"
                type="text"
                placeholder="Filter quizzes..."
                class="hb-input !py-2 flex-1 sm:w-48"
                @keyup.enter="fetchQuizzes"
              />
              <button @click="fetchQuizzes" class="hb-btn-grape !py-2 !px-3.5 text-xs">Go</button>
            </div>
          </div>

          <div v-if="loadingContent" class="text-center py-10 text-ink-muted font-bold">Loading quizzes...</div>
          <div v-else class="space-y-2.5">
            <div
              v-for="q in quizzesList"
              :key="q.id"
              class="p-3.5 rounded-2xl bg-lavender-soft flex items-center justify-between gap-3"
            >
              <div class="min-w-0">
                <p class="font-extrabold text-sm text-ink truncate flex items-center gap-1.5">
                  <span class="truncate">{{ q.title }}</span>
                  <span v-if="q.ai_generated" class="px-2 py-0.5 rounded-full bg-sky text-ink text-[10px] font-extrabold shrink-0">
                    AI
                  </span>
                  <span v-if="!q.is_public" class="px-2 py-0.5 rounded-full bg-lavender text-ink-muted text-[10px] font-extrabold shrink-0">
                    Private
                  </span>
                </p>
                <p class="text-xs font-semibold text-ink-muted truncate">
                  by {{ q.creator_name }} • {{ q.category }} • {{ q.question_count }} Qs • {{ q.plays }} plays
                </p>
              </div>
              <button
                @click="deleteQuizAsAdmin(q)"
                class="p-2 rounded-xl bg-buzzer-soft hover:bg-buzzer text-buzzer-dark hover:text-ink transition shrink-0"
                title="Delete quiz"
                aria-label="Delete quiz"
              >
                <Trash2 class="w-4 h-4" :stroke-width="2.4" />
              </button>
            </div>
          </div>
        </div>

        <!-- All Clubs Overview -->
        <div class="lg:col-span-5 hb-card p-4 sm:p-6 space-y-4">
          <h2 class="text-lg sm:text-xl font-extrabold text-ink flex items-center gap-2">
            <Shield class="w-5 h-5 text-grape" :stroke-width="2.4" />
            <span>Clubs ({{ clubsList.length }})</span>
          </h2>

          <div v-if="clubsList.length === 0" class="text-sm text-ink-muted font-semibold">
            No clubs created yet.
          </div>
          <div v-else class="space-y-2.5">
            <router-link
              v-for="c in clubsList"
              :key="c.id"
              :to="`/clubs/${c.id}`"
              class="block p-3.5 rounded-2xl bg-lavender-soft hover:bg-lavender transition"
            >
              <div class="flex items-center justify-between gap-2">
                <p class="font-extrabold text-sm text-ink truncate">{{ c.name }}</p>
                <span class="px-2 py-0.5 rounded-full bg-white text-grape text-[10px] uppercase font-extrabold shrink-0">
                  {{ c.visibility }}
                </span>
              </div>
              <p class="text-xs font-semibold text-ink-muted mt-0.5">
                Owner: {{ c.owner_name }} • {{ c.member_count }} members • Code: <strong>{{ c.invite_code }}</strong>
              </p>
            </router-link>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import {
  ShieldCheck,
  Radio,
  RefreshCw,
  Activity,
  BarChart3,
  Users,
  BookOpen,
  Wifi,
  PartyPopper,
  Trophy,
  Clock,
  Layers,
  Server,
  Database,
  Bot,
  Sparkles,
  Search,
  Trash2,
  Shield,
} from 'lucide-vue-next'
import api from '../services/api'
import { useAuthStore } from '../store/auth'
import { useNotificationStore } from '../store/notifications'
import UserAvatar from '../components/UserAvatar.vue'

const router = useRouter()
const authStore = useAuthStore()
const notifications = useNotificationStore()

const activeTab = ref('live')
const loading = ref(false)
const loadingUsers = ref(false)
const loadingContent = ref(false)
const autoRefresh = ref(true)
let pollTimer = null

const overview = ref(null)
const usersList = ref([])
const quizzesList = ref([])
const clubsList = ref([])
const userSearch = ref('')
const quizSearch = ref('')

const lastUpdatedLabel = computed(() => {
  if (!overview.value?.generated_at) return 'just now'
  try {
    return new Date(overview.value.generated_at).toLocaleTimeString()
  } catch {
    return 'just now'
  }
})

const fetchOverview = async (silent = false) => {
  if (!silent) loading.value = true
  try {
    const res = await api.admin.getOverview()
    overview.value = res.data
  } catch (err) {
    if (err.response?.status === 403) {
      notifications.error('Admin privileges required')
      router.push('/dashboard')
    } else if (!silent) {
      notifications.error(err.response?.data?.error || 'Failed to load admin dashboard')
    }
  } finally {
    if (!silent) loading.value = false
  }
}

const fetchUsers = async () => {
  loadingUsers.value = true
  try {
    const res = await api.admin.listUsers(userSearch.value, 50)
    usersList.value = res.data || []
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Failed to load users')
  } finally {
    loadingUsers.value = false
  }
}

const fetchQuizzes = async () => {
  loadingContent.value = true
  try {
    const res = await api.admin.listQuizzes(quizSearch.value, 50)
    quizzesList.value = res.data || []
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Failed to load quizzes')
  } finally {
    loadingContent.value = false
  }
}

const fetchClubs = async () => {
  try {
    const res = await api.admin.listClubs()
    clubsList.value = res.data || []
  } catch {
    clubsList.value = []
  }
}

const switchToUsers = async () => {
  activeTab.value = 'users'
  if (usersList.value.length === 0) {
    await fetchUsers()
  }
}

const switchToContent = async () => {
  activeTab.value = 'content'
  await Promise.all([fetchQuizzes(), fetchClubs()])
}

const refreshAll = async () => {
  await fetchOverview(false)
  if (activeTab.value === 'users') await fetchUsers()
  if (activeTab.value === 'content') await Promise.all([fetchQuizzes(), fetchClubs()])
}

const toggleAutoRefresh = () => {
  autoRefresh.value = !autoRefresh.value
}

const toggleAdmin = async (u) => {
  const next = !u.is_admin
  const msg = next
    ? `Grant platform admin access to ${u.username}?`
    : `Revoke platform admin access from ${u.username}?`
  if (!confirm(msg)) return

  try {
    await api.admin.setUserAdmin(u.id, next)
    u.is_admin = next
    notifications.success(`${u.username} is ${next ? 'now an admin' : 'no longer an admin'}`)
    await fetchOverview(true)
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Failed to update role')
  }
}

const deleteQuizAsAdmin = async (q) => {
  if (!confirm(`Delete quiz "${q.title}" permanently?`)) return
  try {
    await api.admin.deleteQuiz(q.id)
    quizzesList.value = quizzesList.value.filter((item) => item.id !== q.id)
    notifications.success(`Removed "${q.title}"`)
    await fetchOverview(true)
  } catch (err) {
    notifications.error(err.response?.data?.error || 'Failed to delete quiz')
  }
}

const matchProgressPercent = (m) => {
  if (!m.total_questions) return 0
  return Math.min(100, Math.round((m.current_question / m.total_questions) * 100))
}

const dailyBarHeight = (val) => {
  const days = overview.value?.analytics?.daily_matches || []
  const max = Math.max(1, ...days.map((d) => d.matches))
  if (val === 0) return 6
  return Math.max(14, Math.round((val / max) * 100))
}

const modeBarWidth = (count) => {
  const types = overview.value?.analytics?.matches_by_type || []
  const total = types.reduce((acc, item) => acc + item.count, 0) || 1
  return Math.max(8, Math.round((count / total) * 100))
}

const modeBarColor = (mt) => {
  switch (mt) {
    case '1v1': return 'bg-buzzer'
    case 'party':
    case 'group': return 'bg-lemon'
    case 'solo': return 'bg-mint'
    case 'bot': return 'bg-sky'
    default: return 'bg-grape'
  }
}

const formatElapsed = (sec) => {
  const s = Math.max(0, sec || 0)
  const mins = Math.floor(s / 60)
  const rem = s % 60
  return `${mins}:${String(rem).padStart(2, '0')}`
}

const formatUptime = (sec) => {
  const s = Math.max(0, sec || 0)
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  const r = s % 60
  if (h > 0) return `${h}h ${m}m`
  if (m > 0) return `${m}m ${r}s`
  return `${r}s`
}

const formatTimeAgo = (iso) => {
  try {
    const diffSec = Math.max(0, Math.floor((Date.now() - new Date(iso).getTime()) / 1000))
    if (diffSec < 60) return `${diffSec}s ago`
    if (diffSec < 3600) return `${Math.floor(diffSec / 60)}m ago`
    if (diffSec < 86400) return `${Math.floor(diffSec / 3600)}h ago`
    return `${Math.floor(diffSec / 86400)}d ago`
  } catch {
    return ''
  }
}

onMounted(async () => {
  await authStore.refreshUser()
  if (!authStore.user?.is_admin) {
    router.push('/dashboard')
    return
  }
  await fetchOverview(false)
  pollTimer = setInterval(() => {
    if (autoRefresh.value) {
      fetchOverview(true)
    }
  }, 5000)
})

onBeforeUnmount(() => {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
})
</script>
