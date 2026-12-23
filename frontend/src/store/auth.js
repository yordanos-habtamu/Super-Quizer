import { defineStore } from 'pinia'
import api from '../services/api'
import ws from '../services/websocket'

export const useAuthStore = defineStore('auth', {
    state: () => ({
        user: null,
        token: localStorage.getItem('auth_token') || null,
        isAuthenticated: !!localStorage.getItem('auth_token')
    }),

    actions: {
        async login(email, password) {
            try {
                const response = await api.auth.login(email, password)

                this.token = response.data.token
                this.user = response.data.user
                this.isAuthenticated = true

                localStorage.setItem('auth_token', response.data.token)
                localStorage.setItem('user', JSON.stringify(response.data.user))

                return { success: true }
            } catch (error) {
                return {
                    success: false,
                    error: error.response?.data?.error || 'Login failed'
                }
            }
        },

        async register(username, email, password) {
            try {
                const response = await api.auth.register(username, email, password)

                this.token = response.data.token
                this.user = response.data.user
                this.isAuthenticated = true

                localStorage.setItem('auth_token', response.data.token)
                localStorage.setItem('user', JSON.stringify(response.data.user))

                return { success: true }
            } catch (error) {
                return {
                    success: false,
                    error: error.response?.data?.error || 'Registration failed'
                }
            }
        },

        async completeOAuth(ticket) {
            try {
                const response = await api.auth.exchangeOAuthTicket(ticket)

                this.token = response.data.token
                this.user = response.data.user
                this.isAuthenticated = true

                localStorage.setItem('auth_token', response.data.token)
                localStorage.setItem('user', JSON.stringify(response.data.user))

                return { success: true }
            } catch (error) {
                return {
                    success: false,
                    error: error.response?.data?.error || 'Social sign-in failed',
                }
            }
        },

        logout() {
            ws.disconnect()
            this.user = null
            this.token = null
            this.isAuthenticated = false

            localStorage.removeItem('auth_token')
            localStorage.removeItem('user')
        },

        loadUserFromStorage() {
            const userStr = localStorage.getItem('user')
            if (userStr) {
                try {
                    this.user = JSON.parse(userStr)
                } catch {
                    localStorage.removeItem('user')
                }
            }
        },

        async refreshUser() {
            if (!this.token) {
                return { success: false }
            }
            try {
                const response = await api.auth.getMe()

                this.user = response.data
                localStorage.setItem('user', JSON.stringify(response.data))

                return { success: true }
            } catch (error) {
                console.error('Failed to refresh user:', error)
                return { success: false }
            }
        }
    }
})
