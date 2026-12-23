/**
 * Renders a high-resolution branded quibble post-match card on an HTML5 Canvas
 * for Instagram & Facebook Feed (1080x1080) or Stories (1080x1920).
 */

const PALETTE = {
  grape: '#3B1E8F',
  grapeDark: '#261162',
  grapePanel: '#2E1675',
  grapeStroke: '#5B3CC4',
  lemon: '#FFD43B',
  lemonShadow: '#C99E10',
  buzzer: '#FF4F8B',
  buzzerShadow: '#C92B63',
  mint: '#2ED6A1',
  mintShadow: '#199F75',
  sky: '#4CC3FF',
  skyShadow: '#1C8FC9',
  ink: '#1E1240',
  inkMuted: '#5D517E',
  white: '#FFFFFF',
  lavender: '#E8E1FF',
}

function drawRoundedRect(ctx, x, y, w, h, r) {
  const radius = Math.min(r, w / 2, h / 2)
  ctx.beginPath()
  ctx.moveTo(x + radius, y)
  ctx.arcTo(x + w, y, x + w, y + h, radius)
  ctx.arcTo(x + w, y + h, x, y + h, radius)
  ctx.arcTo(x, y + h, x, y, radius)
  ctx.arcTo(x, y, x + w, y, radius)
  ctx.closePath()
}

function drawQuibbleMascot(ctx, x, y, size) {
  ctx.save()
  ctx.translate(x, y)
  const scale = size / 64
  ctx.scale(scale, scale)

  // Grape squircle container with subtle rim
  drawRoundedRect(ctx, 0, 0, 64, 64, 18)
  ctx.fillStyle = PALETTE.grapeDark
  ctx.fill()
  ctx.lineWidth = 2.5
  ctx.strokeStyle = 'rgba(255,255,255,0.28)'
  ctx.stroke()

  // Golden 3D bottom lip of speech bubble
  drawRoundedRect(ctx, 11, 15, 42, 31, 15)
  ctx.fillStyle = '#D69408'
  ctx.fill()

  // Lemon speech-bubble body + curved tail
  drawRoundedRect(ctx, 11, 13, 42, 31, 15)
  ctx.fillStyle = PALETTE.lemon
  ctx.fill()

  ctx.beginPath()
  ctx.moveTo(16, 38)
  ctx.quadraticCurveTo(15.5, 45, 13.5, 51)
  ctx.quadraticCurveTo(20, 49, 27, 43)
  ctx.closePath()
  ctx.fillStyle = PALETTE.lemon
  ctx.fill()

  // Buzzer-pink lightning spark inside bubble (with subtle depth shadow)
  ctx.beginPath()
  ctx.moveTo(35.5, 18)
  ctx.lineTo(22.5, 31.8)
  ctx.lineTo(30.6, 31.8)
  ctx.lineTo(27.5, 42.8)
  ctx.lineTo(41.8, 28.2)
  ctx.lineTo(33.5, 28.2)
  ctx.closePath()
  ctx.fillStyle = PALETTE.buzzerShadow
  ctx.fill()

  ctx.beginPath()
  ctx.moveTo(35.5, 16.8)
  ctx.lineTo(22.5, 30.6)
  ctx.lineTo(30.6, 30.6)
  ctx.lineTo(27.5, 41.6)
  ctx.lineTo(41.8, 27)
  ctx.lineTo(33.5, 27)
  ctx.closePath()
  ctx.fillStyle = PALETTE.buzzer
  ctx.fill()

  // Mint top-right sparkle
  ctx.fillStyle = PALETTE.mint
  ctx.beginPath()
  ctx.moveTo(52, 6)
  ctx.lineTo(53.8, 10)
  ctx.lineTo(58, 11.8)
  ctx.lineTo(53.8, 13.6)
  ctx.lineTo(52, 17.6)
  ctx.lineTo(50.2, 13.6)
  ctx.lineTo(46, 11.8)
  ctx.lineTo(50.2, 10)
  ctx.closePath()
  ctx.fill()

  // Sky-blue floating dot accent
  ctx.fillStyle = PALETTE.sky
  ctx.beginPath()
  ctx.arc(51.4, 48.8, 2.7, 0, Math.PI * 2)
  ctx.fill()

  ctx.restore()
}

function wrapTextLines(ctx, text, maxWidth, maxLines = 2) {
  const words = String(text || '').trim().split(/\s+/).filter(Boolean)
  if (words.length === 0) return ['']

  const lines = []
  let current = words[0]
  for (let i = 1; i < words.length; i++) {
    const next = `${current} ${words[i]}`
    if (ctx.measureText(next).width <= maxWidth) {
      current = next
    } else {
      lines.push(current)
      current = words[i]
      if (lines.length === maxLines - 1) {
        // Pack remaining words into last line and truncate with ellipsis if needed
        const rest = [current, ...words.slice(i + 1)].join(' ')
        let trimmed = rest
        while (ctx.measureText(trimmed).width > maxWidth && trimmed.length > 4) {
          trimmed = trimmed.slice(0, -2) + '…'
        }
        lines.push(trimmed)
        return lines
      }
    }
  }
  lines.push(current)
  return lines
}

function getOutcomeTheme(outcome) {
  switch (outcome) {
    case 'win':
      return {
        badgeBg: PALETTE.lemon,
        badgeShadow: PALETTE.lemonShadow,
        badgeText: 'VICTORY',
        headline: 'Settled the debate!',
      }
    case 'tie':
      return {
        badgeBg: PALETTE.sky,
        badgeShadow: PALETTE.skyShadow,
        badgeText: 'DEAD HEAT',
        headline: 'Great minds think alike!',
      }
    case 'solo':
      return {
        badgeBg: PALETTE.mint,
        badgeShadow: PALETTE.mintShadow,
        badgeText: 'PRACTICE RUN',
        headline: 'Sharpening the trivia edge!',
      }
    default:
      return {
        badgeBg: PALETTE.buzzer,
        badgeShadow: PALETTE.buzzerShadow,
        badgeText: 'COMEBACK FUEL',
        headline: 'Tough round — back stronger!',
      }
  }
}

export async function renderShareCard({
  format = 'feed', // 'feed' (1080x1080) or 'story' (1080x1920)
  outcome = 'win',
  username = 'Player',
  quizTitle = 'quibble Trivia',
  category = '',
  score = 0,
  accuracy = 0,
  correctCount = 0,
  totalQuestions = 0,
  xpEarned = 0,
  eloDelta = 0,
  opponentName = '',
  opponentScore = 0,
  showOpponent = true,
  showElo = true,
  encouragementLine = '',
} = {}) {
  const isStory = format === 'story'
  const width = 1080
  const height = isStory ? 1920 : 1080

  const canvas = document.createElement('canvas')
  canvas.width = width
  canvas.height = height
  const ctx = canvas.getContext('2d')

  const theme = getOutcomeTheme(outcome)
  const fontStack = '"Bricolage Grotesque", "Plus Jakarta Sans", system-ui, -apple-system, sans-serif'

  // 1. Background Grape Gradient + Playful Orbs
  const bgGrad = ctx.createLinearGradient(0, 0, width, height)
  bgGrad.addColorStop(0, '#4623A8')
  bgGrad.addColorStop(0.55, PALETTE.grape)
  bgGrad.addColorStop(1, '#25115E')
  ctx.fillStyle = bgGrad
  ctx.fillRect(0, 0, width, height)

  ctx.fillStyle = 'rgba(255, 212, 59, 0.12)'
  ctx.beginPath()
  ctx.arc(width - 90, 140, 210, 0, Math.PI * 2)
  ctx.fill()

  ctx.fillStyle = 'rgba(255, 79, 139, 0.14)'
  ctx.beginPath()
  ctx.arc(110, height - 120, 250, 0, Math.PI * 2)
  ctx.fill()

  ctx.fillStyle = 'rgba(46, 214, 161, 0.11)'
  ctx.beginPath()
  ctx.arc(width - 140, height - 280, 170, 0, Math.PI * 2)
  ctx.fill()

  // 2. Main Inner Frame Card
  const padX = 64
  const padTop = isStory ? 170 : 64
  const padBottom = isStory ? 170 : 64
  const cardW = width - padX * 2
  const cardH = height - padTop - padBottom

  drawRoundedRect(ctx, padX, padTop, cardW, cardH, 48)
  ctx.fillStyle = 'rgba(34, 16, 89, 0.84)'
  ctx.fill()
  ctx.lineWidth = 4
  ctx.strokeStyle = PALETTE.grapeStroke
  ctx.stroke()

  // 3. Header: Mascot + Wordmark + Outcome Pill
  const headerY = padTop + (isStory ? 68 : 48)
  drawQuibbleMascot(ctx, padX + 48, headerY, 84)

  ctx.fillStyle = PALETTE.lemon
  ctx.font = `800 54px ${fontStack}`
  ctx.textBaseline = 'top'
  ctx.textAlign = 'left'
  ctx.fillText('quibble', padX + 150, headerY + 2)

  ctx.fillStyle = PALETTE.lavender
  ctx.font = `600 22px ${fontStack}`
  ctx.fillText('Friendly debates, settled fast.', padX + 152, headerY + 60)

  // Outcome Badge Pill (top right)
  const pillW = 280
  const pillH = 60
  const pillX = padX + cardW - 48 - pillW
  const pillY = headerY + 12

  drawRoundedRect(ctx, pillX, pillY + 6, pillW, pillH, 30)
  ctx.fillStyle = theme.badgeShadow
  ctx.fill()

  drawRoundedRect(ctx, pillX, pillY, pillW, pillH, 30)
  ctx.fillStyle = theme.badgeBg
  ctx.fill()

  ctx.fillStyle = PALETTE.ink
  ctx.font = `800 24px ${fontStack}`
  ctx.textAlign = 'center'
  ctx.textBaseline = 'middle'
  ctx.fillText(theme.badgeText, pillX + pillW / 2, pillY + pillH / 2 + 1)

  // 4. Quiz Title & Headline
  const contentX = padX + 52
  const contentW = cardW - 104
  let cursorY = headerY + (isStory ? 175 : 132)

  if (category) {
    ctx.textAlign = 'left'
    ctx.textBaseline = 'top'
    ctx.fillStyle = PALETTE.mint
    ctx.font = `800 24px ${fontStack}`
    ctx.fillText(category.toUpperCase(), contentX, cursorY)
    cursorY += 42
  }

  ctx.textAlign = 'left'
  ctx.textBaseline = 'top'
  ctx.fillStyle = PALETTE.white
  ctx.font = `800 ${isStory ? 60 : 50}px ${fontStack}`
  const titleLines = wrapTextLines(ctx, quizTitle, contentW, 2)
  titleLines.forEach((line) => {
    ctx.fillText(line, contentX, cursorY)
    cursorY += isStory ? 72 : 60
  })

  ctx.fillStyle = PALETTE.lavender
  ctx.font = `700 ${isStory ? 32 : 26}px ${fontStack}`
  ctx.fillText(theme.headline, contentX, cursorY + 8)
  cursorY += isStory ? 96 : 68

  // 5. Score Spotlight Panel
  const scoreBoxH = isStory ? 310 : 230
  drawRoundedRect(ctx, contentX, cursorY + 8, contentW, scoreBoxH, 36)
  ctx.fillStyle = PALETTE.lemonShadow
  ctx.fill()

  drawRoundedRect(ctx, contentX, cursorY, contentW, scoreBoxH, 36)
  ctx.fillStyle = PALETTE.lemon
  ctx.fill()

  ctx.textAlign = 'center'
  ctx.textBaseline = 'top'
  ctx.fillStyle = PALETTE.inkMuted
  ctx.font = `800 24px ${fontStack}`
  const scoreLabel = showOpponent && opponentName && outcome !== 'solo'
    ? `${username.toUpperCase()}  VS  ${opponentName.toUpperCase()}`
    : `${username.toUpperCase()} • FINAL SCORE`
  ctx.fillText(scoreLabel, contentX + contentW / 2, cursorY + (isStory ? 38 : 26))

  ctx.fillStyle = PALETTE.ink
  ctx.font = `900 ${isStory ? 116 : 96}px ${fontStack}`
  const scoreText = showOpponent && opponentName && outcome !== 'solo'
    ? `${Number(score).toLocaleString()} – ${Number(opponentScore).toLocaleString()}`
    : `${Number(score).toLocaleString()}`
  ctx.fillText(scoreText, contentX + contentW / 2, cursorY + (isStory ? 96 : 68))

  ctx.fillStyle = PALETTE.grape
  ctx.font = `800 26px ${fontStack}`
  ctx.fillText(
    `${Math.round(Number(accuracy) || 0)}% ACCURACY  •  ${correctCount}/${totalQuestions} CORRECT`,
    contentX + contentW / 2,
    cursorY + scoreBoxH - (isStory ? 56 : 44)
  )

  cursorY += scoreBoxH + (isStory ? 54 : 36)

  // 6. Stat Tiles Row (2 Tiles)
  const tileGap = 28
  const tileW = (contentW - tileGap) / 2
  const tileH = isStory ? 190 : 150

  // Tile 1: XP Earned
  drawRoundedRect(ctx, contentX, cursorY + 6, tileW, tileH, 30)
  ctx.fillStyle = PALETTE.mintShadow
  ctx.fill()
  drawRoundedRect(ctx, contentX, cursorY, tileW, tileH, 30)
  ctx.fillStyle = PALETTE.mint
  ctx.fill()

  ctx.textAlign = 'center'
  ctx.textBaseline = 'top'
  ctx.fillStyle = PALETTE.ink
  ctx.font = `800 22px ${fontStack}`
  ctx.fillText('XP EARNED', contentX + tileW / 2, cursorY + (isStory ? 34 : 26))
  ctx.font = `900 ${isStory ? 64 : 52}px ${fontStack}`
  ctx.fillText(`+${xpEarned} XP`, contentX + tileW / 2, cursorY + (isStory ? 82 : 64))

  // Tile 2: ELO Change (if enabled & non-zero) OR Accuracy Grade
  const tile2X = contentX + tileW + tileGap
  const hasElo = showElo && Number(eloDelta) !== 0
  drawRoundedRect(ctx, tile2X, cursorY + 6, tileW, tileH, 30)
  ctx.fillStyle = hasElo ? PALETTE.skyShadow : '#C9BFF2'
  ctx.fill()
  drawRoundedRect(ctx, tile2X, cursorY, tileW, tileH, 30)
  ctx.fillStyle = hasElo ? PALETTE.sky : PALETTE.white
  ctx.fill()

  ctx.fillStyle = hasElo ? PALETTE.ink : PALETTE.inkMuted
  ctx.font = `800 22px ${fontStack}`
  ctx.fillText(hasElo ? 'ELO CHANGE' : 'ACCURACY', tile2X + tileW / 2, cursorY + (isStory ? 34 : 26))
  ctx.fillStyle = hasElo ? PALETTE.ink : PALETTE.grape
  ctx.font = `900 ${isStory ? 64 : 52}px ${fontStack}`
  const tile2Val = hasElo
    ? `${eloDelta > 0 ? '+' : ''}${eloDelta}`
    : `${Math.round(Number(accuracy) || 0)}%`
  ctx.fillText(tile2Val, tile2X + tileW / 2, cursorY + (isStory ? 82 : 64))

  cursorY += tileH + (isStory ? 54 : 34)

  // 7. Encouraging Quote Strip (especially for Story or Loss cards)
  if (encouragementLine && (isStory || outcome === 'loss')) {
    const quoteBoxH = isStory ? 220 : 122
    drawRoundedRect(ctx, contentX, cursorY, contentW, quoteBoxH, 28)
    ctx.fillStyle = 'rgba(255, 255, 255, 0.11)'
    ctx.fill()
    ctx.lineWidth = 2
    ctx.strokeStyle = 'rgba(255, 255, 255, 0.22)'
    ctx.stroke()

    ctx.textAlign = 'center'
    ctx.textBaseline = 'top'
    ctx.fillStyle = PALETTE.white
    ctx.font = `700 ${isStory ? 32 : 24}px ${fontStack}`
    const quoteLines = wrapTextLines(ctx, `“${encouragementLine}”`, contentW - 64, isStory ? 3 : 2)
    const lineHeight = isStory ? 46 : 34
    const totalTextH = quoteLines.length * lineHeight
    let qY = cursorY + (quoteBoxH - totalTextH) / 2
    quoteLines.forEach((line) => {
      ctx.fillText(line, contentX + contentW / 2, qY)
      qY += lineHeight
    })
  }

  // 8. Footer Callout
  const footerY = padTop + cardH - (isStory ? 82 : 52)
  ctx.textAlign = 'center'
  ctx.textBaseline = 'middle'
  ctx.fillStyle = PALETTE.lavender
  ctx.font = `700 24px ${fontStack}`
  ctx.fillText('Challenge me on quibble  •  #quibble', width / 2, footerY)

  const dataUrl = canvas.toDataURL('image/png')
  const blob = await new Promise((resolve) => canvas.toBlob(resolve, 'image/png'))
  const filename = `quibble-match-${format}.png`
  const file = blob ? new File([blob], filename, { type: 'image/png' }) : null

  return { dataUrl, blob, file, filename }
}
