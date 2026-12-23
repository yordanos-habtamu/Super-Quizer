/**
 * Context-aware encouraging messages for players who didn't win a match,
 * written in quibble's warm, sportsmanship-first voice ("Cheer the win, never mock the miss").
 */

export function getLossEncouragement({
  matchType = '1v1',
  yourScore = 0,
  opponentScore = 0,
  accuracy = 0,
  correctCount = 0,
  totalQuestions = 0,
  xpEarned = 0,
  standings = [],
  myUserId = null,
  opponentUsername = 'your opponent',
} = {}) {
  const safeAcc = Math.max(0, Math.min(100, Math.round(Number(accuracy) || 0)))
  const safeCorrect = Math.max(0, Number(correctCount) || 0)
  const safeTotal = Math.max(0, Number(totalQuestions) || 0)
  const safeXP = Math.max(0, Number(xpEarned) || 0)
  const scoreDiff = Math.max(0, (Number(opponentScore) || 0) - (Number(yourScore) || 0))
  const closeThreshold = Math.max(150, Math.round((Number(opponentScore) || 0) * 0.15))

  const silverLining = pickSilverLining({
    accuracy: safeAcc,
    correctCount: safeCorrect,
    totalQuestions: safeTotal,
    xpEarned: safeXP,
    yourScore,
  })

  // 1. Party / Group / Club finish (non-#1)
  if (matchType === 'group' || matchType === 'club') {
    const myEntry = Array.isArray(standings)
      ? standings.find((s) => s.user_id === myUserId)
      : null
    const position = myEntry?.position || 0
    const totalPlayers = Array.isArray(standings) ? standings.length : 0
    const beatenCount = position > 0 ? Math.max(0, totalPlayers - position) : 0

    if (position === 2 || position === 3) {
      return {
        category: 'podium',
        badgeLabel: `#${position} Podium Finish`,
        title: position === 2 ? 'Runner-up finish!' : 'You made the podium!',
        subtitle: beatenCount > 0
          ? `You outscored ${beatenCount} ${beatenCount === 1 ? 'player' : 'players'} — #1 is right within reach.`
          : 'Great battle all the way to the final question.',
        message: position === 2
          ? 'Just one spot shy of the crown! You held your nerve in a packed room and proved you belong at the top.'
          : 'Landing on the podium in a group battle is no small feat. Keep that momentum rolling into the next round!',
        silverLining,
        tip: 'Review the missed questions to lock in #1 next round.',
      }
    }

    return {
      category: 'group_effort',
      badgeLabel: 'Team Spirit',
      title: 'Great round, keep swinging!',
      subtitle: 'Every party match sharpens your speed and instincts.',
      message: `Tough room tonight, and you still brought the energy and banked +${safeXP} XP. Every trivia champ starts with rounds just like this!`,
      silverLining,
      tip: 'Challenge the room to a rematch while the questions are fresh.',
    }
  }

  // 2. Loss vs QuizBot
  if (matchType === 'bot') {
    return {
      category: 'bot_loss',
      badgeLabel: 'Human Comeback',
      title: 'QuizBot got lucky this round!',
      subtitle: 'Machines memorize — humans learn faster.',
      message: scoreDiff <= closeThreshold && opponentScore > 0
        ? `You were only ${scoreDiff.toLocaleString()} pts behind QuizBot! One quicker buzz and the robot goes down.`
        : 'QuizBot had a hot streak, but you just saw its playbook. Review the tricky questions and run it back!',
      silverLining,
      tip: 'Hit Play again to settle the score with QuizBot.',
    }
  }

  // 3. Nail-biter / Close 1v1 loss
  if (opponentScore > 0 && scoreDiff <= closeThreshold) {
    return {
      category: 'close_loss',
      badgeLabel: 'Nail-Biter Finish',
      title: 'Right down to the wire!',
      subtitle: `Only ${scoreDiff.toLocaleString()} pts separated you from ${opponentUsername}.`,
      message: 'Heart-pounding finish! One split-second faster answer and that trophy is yours. You pushed them all the way to the buzzer.',
      silverLining,
      tip: 'Send an instant rematch — you already have their number.',
    }
  }

  // 4. High-accuracy loss (knew the answers, lost on speed/streak)
  if (safeAcc >= 70) {
    return {
      category: 'high_accuracy',
      badgeLabel: 'Sharp Mind',
      title: 'Your knowledge is legit!',
      subtitle: `You nailed ${safeAcc}% of the questions — this one came down to buzz speed.`,
      message: `Getting ${safeCorrect} of ${safeTotal || safeCorrect} right shows serious command of the topic. A tiny boost in confidence on the buzzer will flip the score next time.`,
      silverLining,
      tip: 'Trust your first instinct — your accuracy is already elite.',
    }
  }

  // 5. Solid mid-range effort
  if (safeAcc >= 40) {
    return {
      category: 'solid_effort',
      badgeLabel: 'Leveling Up',
      title: 'Every comeback starts here!',
      subtitle: 'Solid answers, real progress, and fresh XP in the bank.',
      message: `You stayed in the fight, landed ${safeCorrect} right ${safeCorrect === 1 ? 'answer' : 'answers'}, and walked away with +${safeXP} XP. Shake it off and take the next round!`,
      silverLining,
      tip: 'Check the Question Review to turn today’s misses into easy points.',
    }
  }

  // 6. Tough topic / low-accuracy learning round
  return {
    category: 'learning_round',
    badgeLabel: 'Brave Challenger',
    title: 'Tough quiz, brave play!',
    subtitle: 'Stepping into a hard topic is how trivia champs are built.',
    message: 'Nobody starts out knowing everything. You stepped up, finished the round, and picked up new facts along the way — review the answers and watch your score jump next game!',
    silverLining,
    tip: 'Reviewing missed answers is the fastest way to level up.',
  }
}

function pickSilverLining({ accuracy, correctCount, totalQuestions, xpEarned, yourScore }) {
  if (accuracy >= 70) {
    return `Highlight: ${accuracy}% accuracy (${correctCount}/${totalQuestions})`
  }
  if (correctCount > 0) {
    return `Highlight: Nailed ${correctCount} ${correctCount === 1 ? 'question' : 'questions'} & earned +${xpEarned} XP`
  }
  if (xpEarned > 0) {
    return `Highlight: Banked +${xpEarned} XP toward your next level`
  }
  if (yourScore > 0) {
    return `Highlight: Put ${Number(yourScore).toLocaleString()} pts on the board`
  }
  return 'Highlight: Showed up and finished the match strong'
}

/**
 * Generates an editable, sportsmanship-friendly default caption for Instagram & Facebook posts.
 */
export function buildDefaultShareCaption({
  outcome = 'win',
  quizTitle = 'quibble Trivia',
  score = 0,
  accuracy = 0,
  correctCount = 0,
  totalQuestions = 0,
  opponentName = '',
  opponentScore = 0,
  showOpponent = true,
  xpEarned = 0,
  encouragement = null,
} = {}) {
  const formattedScore = Number(score || 0).toLocaleString()
  const safeAcc = Math.round(Number(accuracy) || 0)
  const qTitle = quizTitle?.trim() || 'a trivia round'

  if (outcome === 'solo') {
    return `Just crushed a solo practice run on "${qTitle}" in quibble — ${formattedScore} pts with ${safeAcc}% accuracy (${correctCount}/${totalQuestions})! Think you can beat my score? #quibble #trivia`
  }

  if (outcome === 'win') {
    const vsPart = showOpponent && opponentName
      ? ` against ${opponentName} (${formattedScore}–${Number(opponentScore || 0).toLocaleString()})`
      : ''
    return `Settled the debate on "${qTitle}" in quibble${vsPart}! Scored ${formattedScore} pts with ${safeAcc}% accuracy and +${xpEarned} XP. Who wants next? #quibble #trivianight`
  }

  if (outcome === 'tie') {
    const vsPart = showOpponent && opponentName ? ` with ${opponentName}` : ''
    return `Dead heat on "${qTitle}" in quibble${vsPart} — both locked in at ${formattedScore} pts (${safeAcc}% accuracy)! Rematch is mandatory. #quibble #trivia`
  }

  // Encouraging, upbeat comeback caption for losses
  const comebackHook = encouragement?.category === 'close_loss'
    ? `Came down to the wire on "${qTitle}" in quibble!`
    : `Tough round on "${qTitle}" in quibble, and I'm already plotting the comeback!`
  return `${comebackHook} Put up ${formattedScore} pts (${safeAcc}% accuracy, +${xpEarned} XP). Every round makes you sharper — who's up for a rematch? #quibble #comebackseason #trivia`
}
