import { defineStore } from 'pinia'
import axios from 'axios'

const API_URL = 'http://localhost:7000/api/v1'

export const useAuthStore = defineStore('auth', {
    state: () => ({
        user: null,
        token: localStorage.getItem('auth_token') || null,
        isAuthenticated: !!localStorage.getItem('auth_token')
    }),

    actions: {
        async login(email, password) {
            try {
                const response = await axios.post(`${API_URL}/auth/login`, {
                    email,
                    password
                })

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
                const response = await axios.post(`${API_URL}/auth/register`, {
                    username,
                    email,
                    password
                })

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

        logout() {
            this.user = null
            this.token = null
            this.isAuthenticated = false

            localStorage.removeItem('auth_token')
            localStorage.removeItem('user')
        },

        loadUserFromStorage() {
            const userStr = localStorage.getItem('user')
            if (userStr) {
                this.user = JSON.parse(userStr)
            }
        },

        async refreshUser() {
            try {
                const response = await axios.get(`${API_URL}/users/me`, {
                    headers: {
                        'Authorization': `Bearer ${this.token}`
                    }
                })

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
