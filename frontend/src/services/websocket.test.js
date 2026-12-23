import { describe, it, expect, vi, beforeEach } from 'vitest'
import ws from './websocket'

describe('WebSocketService', () => {
    beforeEach(() => {
        ws.listeners = {}
        ws.disconnect()
    })

    it('removes all listeners for an event when off(event) is called without callback', () => {
        const cb1 = vi.fn()
        const cb2 = vi.fn()
        ws.on('question', cb1)
        ws.on('question', cb2)

        ws.off('question')
        ws.emit('question', { text: 'Hello?' })

        expect(cb1).not.toHaveBeenCalled()
        expect(cb2).not.toHaveBeenCalled()
    })

    it('removes only the specified callback when off(event, cb) is called', () => {
        const cb1 = vi.fn()
        const cb2 = vi.fn()
        ws.on('timer_update', cb1)
        ws.on('timer_update', cb2)

        ws.off('timer_update', cb1)
        ws.emit('timer_update', { time_remaining: 10 })

        expect(cb1).not.toHaveBeenCalled()
        expect(cb2).toHaveBeenCalledWith({ time_remaining: 10 })
    })

    it('suppresses auto-reconnect after intentional disconnect()', () => {
        const closeMock = vi.fn()
        ws.ws = { close: closeMock, onclose: () => {} }
        ws.shouldReconnect = true

        ws.disconnect()

        expect(ws.shouldReconnect).toBe(false)
        expect(closeMock).toHaveBeenCalled()
        expect(ws.ws).toBeNull()
    })
})
