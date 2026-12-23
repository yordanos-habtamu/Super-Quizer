import { describe, it, expect } from 'vitest'
import { getLossEncouragement, buildDefaultShareCaption } from './encouragement'

describe('getLossEncouragement', () => {
  it('detects a close 1v1 nail-biter loss', () => {
    const res = getLossEncouragement({
      matchType: '1v1',
      yourScore: 1850,
      opponentScore: 1950,
      accuracy: 60,
      correctCount: 6,
      totalQuestions: 10,
      xpEarned: 45,
      opponentUsername: 'Theo',
    })
    expect(res.category).toBe('close_loss')
    expect(res.title).toContain('wire')
    expect(res.subtitle).toContain('Theo')
  })

  it('celebrates high accuracy even when losing on speed', () => {
    const res = getLossEncouragement({
      matchType: '1v1',
      yourScore: 1100,
      opponentScore: 2200,
      accuracy: 80,
      correctCount: 8,
      totalQuestions: 10,
      xpEarned: 60,
    })
    expect(res.category).toBe('high_accuracy')
    expect(res.subtitle).toContain('80%')
    expect(res.silverLining).toContain('80% accuracy')
  })

  it('gives playful encouragement for QuizBot losses', () => {
    const res = getLossEncouragement({
      matchType: 'bot',
      yourScore: 900,
      opponentScore: 1600,
      accuracy: 50,
      correctCount: 5,
      totalQuestions: 10,
      xpEarned: 35,
    })
    expect(res.category).toBe('bot_loss')
    expect(res.title).toContain('QuizBot')
  })

  it('celebrates podium finishes in group matches', () => {
    const res = getLossEncouragement({
      matchType: 'group',
      yourScore: 2100,
      accuracy: 70,
      correctCount: 7,
      totalQuestions: 10,
      xpEarned: 55,
      myUserId: 9,
      standings: [
        { position: 1, user_id: 2, score: 2500 },
        { position: 2, user_id: 9, score: 2100 },
        { position: 3, user_id: 4, score: 1700 },
        { position: 4, user_id: 5, score: 1200 },
      ],
    })
    expect(res.category).toBe('podium')
    expect(res.badgeLabel).toContain('#2')
    expect(res.subtitle).toContain('2 players')
  })

  it('offers warm learning encouragement on tough low-accuracy quizzes', () => {
    const res = getLossEncouragement({
      matchType: '1v1',
      yourScore: 200,
      opponentScore: 1900,
      accuracy: 20,
      correctCount: 2,
      totalQuestions: 10,
      xpEarned: 20,
    })
    expect(res.category).toBe('learning_round')
    expect(res.message).toContain('review')
  })
})

describe('buildDefaultShareCaption', () => {
  it('omits opponent name when showOpponent is false', () => {
    const caption = buildDefaultShareCaption({
      outcome: 'win',
      quizTitle: 'World Capitals',
      score: 2400,
      accuracy: 90,
      opponentName: 'SecretRival',
      opponentScore: 1800,
      showOpponent: false,
      xpEarned: 120,
    })
    expect(caption).not.toContain('SecretRival')
    expect(caption).toContain('World Capitals')
    expect(caption).toContain('#quibble')
  })

  it('produces an encouraging comeback caption for losses', () => {
    const caption = buildDefaultShareCaption({
      outcome: 'loss',
      quizTitle: 'Space Exploration',
      score: 1200,
      accuracy: 60,
      xpEarned: 40,
    })
    expect(caption).toContain('comeback')
    expect(caption).toContain('Space Exploration')
  })
})
