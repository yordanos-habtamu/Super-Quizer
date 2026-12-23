import { defineStore } from 'pinia'
import ws from '../services/websocket'
import { useAuthStore } from './auth'
import { useNotificationStore } from './notifications'

export const useGameStore = defineStore('game', {
    state: () => ({
        matchId: null,
        dbMatchId: null,
        quizId: null,
        quizTitle: '',
        category: '',
        matchType: '1v1', // 1v1, solo, bot, group, club
        opponentId: null,
        opponentUsername: 'Opponent',
        winnerId: null,
        myUserId: null,
        currentQuestion: null,
        questionNum: 0,
        totalQuestions: 0,
        timeLimit: 15,
        timeRemaining: 0,
        yourScore: 0,
        opponentScore: 0,
        streak: 0,
        standings: [],
        gameStatus: 'idle', // idle, queued, matched, playing, completed
        answered: false,
        selectedOption: null,
        lastAnswer: null,
        forfeit: false,
        forfeitMessage: '',
        errorMessage: '',
        durationSeconds: 0,
        xpEarned: 0,
        eloDelta: 0,
        correctCount: 0,
        accuracy: 0,
        botOfferAvailable: false,
        incomingChallenge: null,
        lobby: null,
        recentEmote: null,
        _emoteTimer: null,
        _wsInitialized: false,
        _sendRetryTimer: null,
    }),

    actions: {
        initializeWebSocket() {
            ws.connect()
            if (this._wsInitialized) return
            this._wsInitialized = true

            ws.off('match_found')
            ws.off('match_state_sync')
            ws.off('bot_match_available')
            ws.off('question')
            ws.off('timer_update')
            ws.off('answer_result')
            ws.off('score_update')
            ws.off('player_disconnected')
            ws.off('match_complete')
            ws.off('challenge_received')
            ws.off('challenge_sent')
            ws.off('challenge_declined')
            ws.off('room_updated')
            ws.off('emote')
            ws.off('error')

            ws.on('match_found', (data) => {
                this._clearRetry()
                const authStore = useAuthStore()
                this.myUserId = authStore.user?.id || null
                this.matchId = data.match_id
                this.quizId = data.quiz_id
                this.matchType = data.match_type || '1v1'
                this.opponentId = data.opponent_id ?? null
                this.opponentUsername = data.opponent_username || 'Opponent'
                this.standings = data.players || []
                this.yourScore = 0
                this.opponentScore = 0
                this.streak = 0
                this.gameStatus = 'matched'
                this.forfeit = false
                this.forfeitMessage = ''
                this.errorMessage = ''
                this.botOfferAvailable = false
                this.incomingChallenge = null
                this.lobby = null
            })

            ws.on('match_state_sync', (data) => {
                const authStore = useAuthStore()
                this.myUserId = authStore.user?.id || null
                this.matchId = data.match_id
                this.quizId = data.quiz_id
                this.matchType = data.match_type || '1v1'
                this.opponentId = data.opponent_id ?? null
                this.opponentUsername = data.opponent_username || 'Opponent'
                this.opponentScore = data.opponent_score || 0
                this.yourScore = data.your_score || 0
                this.streak = data.streak || 0
                this.questionNum = data.question_num || 0
                this.totalQuestions = data.total_questions || 0
                this.timeLimit = data.time_limit || 15
                this.timeRemaining = data.time_remaining || 0
                this.currentQuestion = data.question || null
                this.answered = !!data.answered
                this.selectedOption = typeof data.selected_option === 'number' ? data.selected_option : null
                this.standings = data.standings || []
                this.gameStatus = data.status === 'in_progress' ? 'playing' : 'matched'
            })

            ws.on('bot_match_available', () => {
                this.botOfferAvailable = true
            })

            ws.on('question', (data) => {
                this.currentQuestion = data.question
                this.questionNum = data.question_num
                this.totalQuestions = data.total_questions
                this.timeLimit = data.time_limit || 15
                this.timeRemaining = data.time_limit || 15
                this.gameStatus = 'playing'
                this.answered = false
                this.selectedOption = null
                this.lastAnswer = null
                this.errorMessage = ''
            })

            ws.on('timer_update', (data) => {
                this.timeRemaining = data.time_remaining
            })

            ws.on('answer_result', (data) => {
                this.yourScore = data.your_score
                this.streak = data.streak
                if (typeof data.selected === 'number') {
                    this.selectedOption = data.selected
                }
                this.lastAnswer = {
                    correct: data.correct,
                    correctAnswer: data.correct_answer,
                    pointsEarned: data.points_earned,
                    explanation: data.explanation || '',
                }
            })

            ws.on('score_update', (data) => {
                if (Array.isArray(data.standings)) {
                    this.standings = data.standings
                }
                if (data.scores) {
                    const authStore = useAuthStore()
                    const myId = this.myUserId || authStore.user?.id
                    Object.keys(data.scores).forEach((userId) => {
                        const userIdNum = parseInt(userId, 10)
                        if (userIdNum === myId) {
                            this.yourScore = data.scores[userId]
                        } else if (userIdNum === this.opponentId) {
                            this.opponentScore = data.scores[userId]
                        }
                    })
                }
            })

            ws.on('player_disconnected', (data) => {
                this.forfeit = true
                this.forfeitMessage = data.message || 'Your opponent disconnected. You win by forfeit!'
            })

            ws.on('challenge_received', (data) => {
                this.incomingChallenge = data
            })

            ws.on('challenge_sent', (data) => {
                const notifications = useNotificationStore()
                notifications.success(
                    `Challenge sent for "${data.quiz_title}". Waiting for response...`,
                    data.is_rematch ? 'Rematch Requested' : 'Challenge Sent'
                )
            })

            ws.on('challenge_declined', (data) => {
                const notifications = useNotificationStore()
                notifications.error(data.message || 'Your challenge was declined.', 'Challenge Declined')
            })

            ws.on('room_updated', (data) => {
                this.lobby = data
            })

            ws.on('emote', (data) => {
                if (this._emoteTimer) clearTimeout(this._emoteTimer)
                this.recentEmote = data
                this._emoteTimer = setTimeout(() => {
                    this.recentEmote = null
                }, 2500)
            })

            ws.on('error', (data) => {
                const msg = data?.error || 'An unexpected game error occurred'
                this.errorMessage = msg
                const notifications = useNotificationStore()
                notifications.error(msg)
            })

            ws.on('match_complete', (data) => {
                this.gameStatus = 'completed'
                this.dbMatchId = data.db_match_id || null
                if (data.quiz_title) {
                    this.quizTitle = data.quiz_title
                }
                if (data.category) {
                    this.category = data.category
                }
                this.winnerId = data.winner_id || 0
                this.matchType = data.match_type || this.matchType
                this.forfeit = !!data.forfeit
                this.durationSeconds = data.duration_seconds || 0
                if (data.total_questions) {
                    this.totalQuestions = data.total_questions
                }
                if (Array.isArray(data.standings)) {
                    this.standings = data.standings
                }

                const authStore = useAuthStore()
                const myId = this.myUserId || authStore.user?.id
                const finalScores = data.final_scores || {}
                Object.keys(finalScores).forEach((userId) => {
                    const userIdNum = parseInt(userId, 10)
                    if (userIdNum === myId) {
                        this.yourScore = finalScores[userId]
                    } else if (userIdNum === this.opponentId) {
                        this.opponentScore = finalScores[userId]
                    }
                })

                const myStats = data.player_stats?.[String(myId)]
                if (myStats) {
                    this.xpEarned = myStats.xp_earned || 0
                    this.eloDelta = myStats.elo_delta || 0
                    this.correctCount = myStats.correct_count || 0
                    this.accuracy = myStats.accuracy || 0
                }
            })
        },

        _clearRetry() {
            if (this._sendRetryTimer) {
                clearTimeout(this._sendRetryTimer)
                this._sendRetryTimer = null
            }
        },

        _sendWhenConnected(fn) {
            this.initializeWebSocket()
            this._clearRetry()
            let attempts = 0
            const attempt = () => {
                if (ws.ws && ws.ws.readyState === WebSocket.OPEN) {
                    fn()
                } else if (attempts < 20) {
                    attempts++
                    this._sendRetryTimer = setTimeout(attempt, 400)
                } else {
                    this.errorMessage = 'Unable to connect to game server. Please try again.'
                }
            }
            attempt()
        },

        joinQueue(quizId) {
            this.gameStatus = 'queued'
            this.quizId = quizId
            this.botOfferAvailable = false
            this.errorMessage = ''
            this._sendWhenConnected(() => {
                if (this.gameStatus === 'queued') {
                    ws.joinQueue(quizId)
                }
            })
        },

        leaveQueue() {
            this._clearRetry()
            if (this.quizId) {
                ws.leaveQueue(this.quizId)
            }
            this.resetGame()
        },

        startSolo(quizId) {
            this.resetGame()
            this.quizId = quizId
            this.matchType = 'solo'
            this._sendWhenConnected(() => ws.startSolo(quizId))
        },

        startBotMatch(quizId) {
            this._clearRetry()
            this.quizId = quizId
            this.matchType = 'bot'
            this.botOfferAvailable = false
            this._sendWhenConnected(() => ws.startBotMatch(quizId))
        },

        rejoinMatch(matchId) {
            this._sendWhenConnected(() => ws.rejoinMatch(matchId))
        },

        sendChallenge(toUserId, quizId, isRematch = false) {
            this._sendWhenConnected(() => ws.sendChallenge(toUserId, quizId, isRematch))
        },

        acceptChallenge() {
            if (!this.incomingChallenge) return
            const id = this.incomingChallenge.challenge_id
            this.incomingChallenge = null
            this._sendWhenConnected(() => ws.acceptChallenge(id))
        },

        declineChallenge() {
            if (!this.incomingChallenge) return
            const id = this.incomingChallenge.challenge_id
            this.incomingChallenge = null
            this._sendWhenConnected(() => ws.declineChallenge(id))
        },

        createLobby(quizId, clubId = null) {
            this._sendWhenConnected(() => ws.createRoom(quizId, clubId))
        },

        joinLobby(code) {
            this._sendWhenConnected(() => ws.joinRoom(code))
        },

        setLobbyReady(ready) {
            if (!this.lobby?.code) return
            ws.setRoomReady(this.lobby.code, ready)
        },

        leaveLobby() {
            if (this.lobby?.code) {
                ws.leaveRoom(this.lobby.code)
            }
            this.lobby = null
        },

        startLobby() {
            if (!this.lobby?.code) return
            ws.startRoom(this.lobby.code)
        },

        submitAnswer(answerIndex) {
            if (!this.answered && this.matchId) {
                this.answered = true
                this.selectedOption = answerIndex
                ws.submitAnswer(this.matchId, answerIndex)
            }
        },

        sendEmote(emote) {
            if (this.matchId) {
                ws.sendEmote(this.matchId, emote)
            }
        },

        leaveMatch() {
            if (this.matchId) {
                ws.leaveMatch(this.matchId)
            }
            this.resetGame()
        },

        resetGame() {
            this._clearRetry()
            this.matchId = null
            this.dbMatchId = null
            this.quizId = null
            this.quizTitle = ''
            this.category = ''
            this.matchType = '1v1'
            this.opponentId = null
            this.opponentUsername = 'Opponent'
            this.winnerId = null
            this.currentQuestion = null
            this.questionNum = 0
            this.totalQuestions = 0
            this.timeLimit = 15
            this.timeRemaining = 0
            this.yourScore = 0
            this.opponentScore = 0
            this.streak = 0
            this.standings = []
            this.gameStatus = 'idle'
            this.answered = false
            this.selectedOption = null
            this.lastAnswer = null
            this.forfeit = false
            this.forfeitMessage = ''
            this.errorMessage = ''
            this.durationSeconds = 0
            this.xpEarned = 0
            this.eloDelta = 0
            this.correctCount = 0
            this.accuracy = 0
            this.recentEmote = null
            this.botOfferAvailable = false
        },
    },
})
