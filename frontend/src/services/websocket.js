class WebSocketService {
    constructor() {
        this.ws = null
        this.listeners = {}
        this.reconnectAttempts = 0
        this.maxReconnectAttempts = 5
        this.reconnectDelay = 3000
    }

    connect() {
        const token = localStorage.getItem('auth_token')
        if (!token) {
            console.error('No auth token found')
            return
        }

        const wsUrl = `ws://localhost:7000/api/v1/ws?token=${token}`

        this.ws = new WebSocket(wsUrl)

        this.ws.onopen = () => {
            console.log('WebSocket connected')
            this.reconnectAttempts = 0
            this.emit('connected')
        }

        this.ws.onmessage = (event) => {
            try {
                const message = JSON.parse(event.data)
                console.log('WebSocket message:', message)

                // Emit event based on message type
                if (message.type) {
                    this.emit(message.type, message.data)
                }
            } catch (error) {
                console.error('Failed to parse WebSocket message:', error)
            }
        }

        this.ws.onerror = (error) => {
            console.error('WebSocket error:', error)
            this.emit('error', error)
        }

        this.ws.onclose = () => {
            console.log('WebSocket disconnected')
            this.emit('disconnected')
            this.attemptReconnect()
        }
    }

    attemptReconnect() {
        if (this.reconnectAttempts < this.maxReconnectAttempts) {
            this.reconnectAttempts++
            console.log(`Reconnecting... Attempt ${this.reconnectAttempts}`)
            setTimeout(() => this.connect(), this.reconnectDelay)
        }
    }

    disconnect() {
        if (this.ws) {
            this.ws.close()
            this.ws = null
        }
    }

    send(type, data = {}) {
        console.log('📡 Sending WebSocket message:', { type, data, readyState: this.ws?.readyState })
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            const message = { type, data }
            this.ws.send(JSON.stringify(message))
            console.log('✅ Message sent successfully')
        } else {
            console.error('❌ WebSocket not connected', { readyState: this.ws?.readyState })
        }
    }

    // Event listeners
    on(event, callback) {
        if (!this.listeners[event]) {
            this.listeners[event] = []
        }
        this.listeners[event].push(callback)
    }

    off(event, callback) {
        if (this.listeners[event]) {
            this.listeners[event] = this.listeners[event].filter(cb => cb !== callback)
        }
    }

    emit(event, data) {
        if (this.listeners[event]) {
            this.listeners[event].forEach(callback => callback(data))
        }
    }

    // Game-specific methods
    joinQueue(quizId, level) {
        this.send('join_queue', { quiz_id: quizId, level })
    }

    leaveQueue(quizId) {
        this.send('leave_queue', { quiz_id: quizId })
    }

    submitAnswer(matchId, answerIndex) {
        this.send('answer', { match_id: matchId, answer_index: answerIndex })
    }

    leaveMatch(matchId) {
        this.send('leave_match', { match_id: matchId })
    }
}

// Export singleton instance
export default new WebSocketService()
