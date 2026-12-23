import { describe, it, expect, beforeEach, vi } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useGameStore } from './game'
import { useAuthStore } from './auth'
import ws from '../services/websocket'

describe('useGameStore', () => {
    beforeEach(() => {
        setActivePinia(createPinia())
        ws.listeners = {}
        vi.spyOn(ws, 'connect').mockImplementation(() => {})
    })

    it('handles full match lifecycle and updates XP, ELO, accuracy, and resetGame()', () => {
        const authStore = useAuthStore()
        authStore.user = { id: 7, username: 'alice' }

        const gameStore = useGameStore()
        gameStore._wsInitialized = false
        gameStore.initializeWebSocket()

        ws.emit('match_found', {
            match_id: 'match_abc',
            quiz_id: 3,
            match_type: '1v1',
            opponent_id: 9,
            opponent_username: 'bob',
        })
        expect(gameStore.gameStatus).toBe('matched')
        expect(gameStore.opponentUsername).toBe('bob')

        ws.emit('question', {
            question_num: 1,
            total_questions: 5,
            time_limit: 15,
            question: { text: 'Capital of France?', options: ['London', 'Paris'], points: 10 },
        })
        expect(gameStore.gameStatus).toBe('playing')
        expect(gameStore.questionNum).toBe(1)

        ws.emit('answer_result', {
            correct: true,
            correct_answer: 1,
            selected: 1,
            points_earned: 22,
            your_score: 22,
            streak: 1,
            explanation: 'Paris is the capital of France.',
        })
        expect(gameStore.yourScore).toBe(22)
        expect(gameStore.lastAnswer.explanation).toBe('Paris is the capital of France.')

        ws.emit('match_complete', {
            winner_id: 7,
            match_type: '1v1',
            forfeit: false,
            duration_seconds: 38,
            total_questions: 5,
            final_scores: { '7': 95, '9': 60 },
            player_stats: {
                '7': { xp_earned: 140, elo_delta: 16, correct_count: 4, accuracy: 80 },
            },
        })
        expect(gameStore.gameStatus).toBe('completed')
        expect(gameStore.winnerId).toBe(7)
        expect(gameStore.xpEarned).toBe(140)
        expect(gameStore.eloDelta).toBe(16)
        expect(gameStore.accuracy).toBe(80)
        expect(gameStore.durationSeconds).toBe(38)

        gameStore.resetGame()
        expect(gameStore.winnerId).toBeNull()
        expect(gameStore.matchId).toBeNull()
        expect(gameStore.eloDelta).toBe(0)
        expect(gameStore.gameStatus).toBe('idle')
    })
})
