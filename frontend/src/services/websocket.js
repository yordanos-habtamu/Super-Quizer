function resolveWsBaseUrl() {
    const configured = import.meta.env.VITE_WS_URL || 'ws://localhost:7000/api/v1/ws'
    if (configured.startsWith('/')) {
        const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
        return `${proto}//${window.location.host}${configured}`
    }
    return configured
}

class WebSocketService {
    constructor() {
        this.ws = null
        this.listeners = {}
        this.reconnectAttempts = 0
        this.maxReconnectAttempts = 5
        this.reconnectDelay = 3000
        this.shouldReconnect = false
        this.reconnectTimer = null
    }

    connect() {
        const token = localStorage.getItem('auth_token')
        if (!token) {
            console.error('No auth token found')
            return
        }

        if (
            this.ws &&
            (this.ws.readyState === WebSocket.OPEN || this.ws.readyState === WebSocket.CONNECTING)
        ) {
            return
        }

        this.shouldReconnect = true
        if (this.reconnectTimer) {
            clearTimeout(this.reconnectTimer)
            this.reconnectTimer = null
        }

        const wsUrl = `${resolveWsBaseUrl()}?token=${encodeURIComponent(token)}`
        this.ws = new WebSocket(wsUrl)

        this.ws.onopen = () => {
            this.reconnectAttempts = 0
            this.emit('connected')
        }

        this.ws.onmessage = (event) => {
            try {
                const message = JSON.parse(event.data)
                if (message.type) {
                    this.emit(message.type, message.data)
                }
            } catch (error) {
                console.error('Failed to parse WebSocket message:', error)
            }
        }

        this.ws.onerror = (error) => {
            console.error('WebSocket error:', error)
            this.emit('ws_error', error)
        }

        this.ws.onclose = () => {
            this.emit('disconnected')
            if (this.shouldReconnect) {
                this.attemptReconnect()
            }
        }
    }

    attemptReconnect() {
        if (this.reconnectAttempts < this.maxReconnectAttempts) {
            this.reconnectAttempts++
            this.reconnectTimer = setTimeout(() => {
                this.reconnectTimer = null
                if (this.shouldReconnect) {
                    this.connect()
                }
            }, this.reconnectDelay)
        }
    }

    disconnect() {
        this.shouldReconnect = false
        if (this.reconnectTimer) {
            clearTimeout(this.reconnectTimer)
            this.reconnectTimer = null
        }
        if (this.ws) {
            this.ws.onclose = null
            this.ws.close()
            this.ws = null
        }
    }

    send(type, data = {}) {
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify({ type, data }))
            return true
        }
        return false
    }

    // Event listeners
    on(event, callback) {
        if (!this.listeners[event]) {
            this.listeners[event] = []
        }
        this.listeners[event].push(callback)
    }

    off(event, callback) {
        if (!this.listeners[event]) return
        if (!callback) {
            this.listeners[event] = []
            return
        }
        this.listeners[event] = this.listeners[event].filter(cb => cb !== callback)
    }

    emit(event, data) {
        if (this.listeners[event]) {
            this.listeners[event].forEach(callback => callback(data))
        }
    }

    // Game-specific methods
    joinQueue(quizId) {
        return this.send('join_queue', { quiz_id: quizId })
    }

    leaveQueue(quizId) {
        return this.send('leave_queue', { quiz_id: quizId })
    }

    submitAnswer(matchId, answerIndex) {
        return this.send('answer', { match_id: matchId, answer_index: answerIndex })
    }

    leaveMatch(matchId) {
        return this.send('leave_match', { match_id: matchId })
    }

    startSolo(quizId) {
        return this.send('start_solo', { quiz_id: quizId })
    }

    startBotMatch(quizId) {
        return this.send('start_bot_match', { quiz_id: quizId })
    }

    rejoinMatch(matchId) {
        return this.send('rejoin_match', { match_id: matchId })
    }

    sendChallenge(toUserId, quizId, isRematch = false) {
        return this.send('challenge_send', {
            to_user_id: toUserId,
            quiz_id: quizId,
            is_rematch: isRematch,
        })
    }

    acceptChallenge(challengeId) {
        return this.send('challenge_accept', { challenge_id: challengeId })
    }

    declineChallenge(challengeId) {
        return this.send('challenge_decline', { challenge_id: challengeId })
    }

    createRoom(quizId, clubId = null) {
        return this.send('room_create', { quiz_id: quizId, club_id: clubId })
    }

    joinRoom(code) {
        return this.send('room_join', { code })
    }

    setRoomReady(code, ready) {
        return this.send('room_ready', { code, ready })
    }

    leaveRoom(code) {
        return this.send('room_leave', { code })
    }

    startRoom(code) {
        return this.send('room_start', { code })
    }

    sendEmote(matchId, emote) {
        return this.send('emote', { match_id: matchId, emote })
    }
}

export default new WebSocketService()
