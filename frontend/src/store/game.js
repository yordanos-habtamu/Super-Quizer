import { defineStore } from 'pinia'
import ws from '../services/websocket'
import { useAuthStore } from './auth'

export const useGameStore = defineStore('game', {
    state: () => ({
        matchId: null,
        quizId: null,
        opponentId: null,
        winnerId: null,
        myUserId: null, // Store current user ID here
        currentQuestion: null,
        questionNum: 0,
        totalQuestions: 0,
        timeRemaining: 0,
        yourScore: 0,
        opponentScore: 0,
        streak: 0,
        gameStatus: 'idle', // idle, queued, matched, playing, completed
        answered: false,
        lastAnswer: null,
    }),

    actions: {
        initializeWebSocket() {
            // Only connect if not already connected
            if (!ws.ws || ws.ws.readyState !== WebSocket.OPEN) {
                ws.connect()
            }

            // Remove old listeners to avoid duplicates
            ws.off('match_found')
            ws.off('question')
            ws.off('timer_update')
            ws.off('answer_result')
            ws.off('score_update')
            ws.off('match_complete')

            // Listen for match found
            ws.on('match_found', (data) => {
                this.matchId = data.match_id
                this.quizId = data.quiz_id
                this.opponentId = data.opponent_id
                this.gameStatus = 'matched'

                // Store current user ID from auth store
                const authStore = useAuthStore()
                this.myUserId = authStore.user?.id
            })

            // Listen for questions
            ws.on('question', (data) => {
                this.currentQuestion = data.question
                this.questionNum = data.question_num
                this.totalQuestions = data.total_questions
                this.timeRemaining = data.time_limit
                this.gameStatus = 'playing'
                this.answered = false
                this.lastAnswer = null
            })

            // Listen for timer updates
            ws.on('timer_update', (data) => {
                this.timeRemaining = data.time_remaining
            })

            // Listen for answer results
            ws.on('answer_result', (data) => {
                this.yourScore = data.your_score
                this.streak = data.streak
                this.lastAnswer = {
                    correct: data.correct,
                    correctAnswer: data.correct_answer,
                    pointsEarned: data.points_earned,
                }
            })

            // Listen for score updates (both players' scores)
            ws.on('score_update', (data) => {
                if (data.scores) {
                    // Use opponentId to identify which score is which
                    // The scores object has WebSocket userIDs as keys
                    Object.keys(data.scores).forEach(userId => {
                        const userIdNum = parseInt(userId)
                        if (userIdNum === this.opponentId) {
                            // This is opponent's score
                            this.opponentScore = data.scores[userId]
                        } else {
                            // This must be my score
                            this.yourScore = data.scores[userId]
                        }
                    })
                }
            })

            // Listen for match complete
            ws.on('match_complete', (data) => {
                this.gameStatus = 'completed'

                // Store final match data
                this.winnerId = data.winner_id
                const finalScores = data.final_scores || {}

                // Use opponentId to identify which score is which
                Object.keys(finalScores).forEach(userId => {
                    const userIdNum = parseInt(userId)
                    if (userIdNum === this.opponentId) {
                        // This is opponent's score
                        this.opponentScore = finalScores[userId]
                    } else {
                        // This must be my score
                        this.yourScore = finalScores[userId]
                    }
                })
            })
        },

        joinQueue(quizId, userLevel) {
            console.log('🎮 Joining queue:', { quizId, userLevel })
            this.gameStatus = 'queued'
            this.quizId = quizId

            // Ensure WebSocket is connected before sending
            const sendJoinQueue = () => {
                if (ws.ws && ws.ws.readyState === WebSocket.OPEN) {
                    ws.joinQueue(quizId, userLevel)
                    console.log('📤 Sent join_queue message')
                } else {
                    console.log('⏳ Waiting for WebSocket connection...')
                    // Retry after 500ms if not connected
                    setTimeout(sendJoinQueue, 500)
                }
            }

            sendJoinQueue()
        },

        leaveQueue() {
            if (this.quizId) {
                ws.leaveQueue(this.quizId)
            }
            this.resetGame()
        },

        submitAnswer(answerIndex) {
            if (!this.answered && this.matchId) {
                this.answered = true
                ws.submitAnswer(this.matchId, answerIndex)
            }
        },

        leaveMatch() {
            if (this.matchId) {
                ws.leaveMatch(this.matchId)
            }
            this.resetGame()
        },

        resetGame() {
            this.matchId = null
            this.quizId = null
            this.opponentId = null
            this.currentQuestion = null
            this.questionNum = 0
            this.totalQuestions = 0
            this.timeRemaining = 0
            this.yourScore = 0
            this.opponentScore = 0
            this.streak = 0
            this.gameStatus = 'idle'
            this.answered = false
            this.lastAnswer = null
        },
    },
})
