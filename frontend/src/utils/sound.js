// Zero-dependency Web Audio synthesizer for subtle gameplay sound effects

const MUTE_STORAGE_KEY = 'quizmaster_muted'

class SoundManager {
    constructor() {
        this.ctx = null
        this.muted = localStorage.getItem(MUTE_STORAGE_KEY) === 'true'
    }

    _ensureCtx() {
        if (this.muted) return null
        if (!this.ctx) {
            const AudioCtx = window.AudioContext || window.webkitAudioContext
            if (!AudioCtx) return null
            this.ctx = new AudioCtx()
        }
        if (this.ctx.state === 'suspended') {
            this.ctx.resume().catch(() => {})
        }
        return this.ctx
    }

    setMuted(muted) {
        this.muted = !!muted
        localStorage.setItem(MUTE_STORAGE_KEY, String(this.muted))
    }

    toggleMute() {
        this.setMuted(!this.muted)
        return this.muted
    }

    _tone(freq, duration, type = 'sine', volume = 0.08, delay = 0) {
        const ctx = this._ensureCtx()
        if (!ctx) return
        const start = ctx.currentTime + delay
        const osc = ctx.createOscillator()
        const gain = ctx.createGain()
        osc.type = type
        osc.frequency.setValueAtTime(freq, start)
        gain.gain.setValueAtTime(volume, start)
        gain.gain.exponentialRampToValueAtTime(0.001, start + duration)
        osc.connect(gain)
        gain.connect(ctx.destination)
        osc.start(start)
        osc.stop(start + duration)
    }

    playCorrect() {
        this._tone(523.25, 0.12, 'triangle', 0.1, 0)
        this._tone(659.25, 0.18, 'triangle', 0.1, 0.09)
    }

    playWrong() {
        this._tone(220, 0.18, 'sawtooth', 0.06, 0)
        this._tone(165, 0.22, 'sawtooth', 0.06, 0.12)
    }

    playTick() {
        this._tone(880, 0.04, 'sine', 0.03, 0)
    }

    playVictory() {
        this._tone(523.25, 0.12, 'triangle', 0.1, 0)
        this._tone(659.25, 0.12, 'triangle', 0.1, 0.1)
        this._tone(783.99, 0.25, 'triangle', 0.1, 0.2)
    }
}

export default new SoundManager()
