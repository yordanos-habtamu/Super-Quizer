import { defineStore } from 'pinia'
import api from '../services/api'

export const useQuizStore = defineStore('quizzes', {
    state: () => ({
        quizzes: [],
        selectedQuiz: null,
        loading: false,
        error: null,
        filters: {
            category: '',
            difficulty: '',
        },
    }),

    actions: {
        async fetchQuizzes() {
            this.loading = true
            this.error = null

            try {
                const response = await api.quizzes.list(this.filters)
                this.quizzes = response.data
            } catch (error) {
                this.error = error.response?.data?.error || 'Failed to fetch quizzes'
            } finally {
                this.loading = false
            }
        },

        async getQuiz(quizId) {
            try {
                const response = await api.quizzes.get(quizId)
                this.selectedQuiz = response.data
                return response.data
            } catch (error) {
                this.error = error.response?.data?.error || 'Failed to fetch quiz'
                throw error
            }
        },

        setFilter(filterType, value) {
            this.filters[filterType] = value
            this.fetchQuizzes()
        },

        clearFilters() {
            this.filters.category = ''
            this.filters.difficulty = ''
            this.fetchQuizzes()
        },
    },

    getters: {
        categories: (state) => {
            const cats = new Set(state.quizzes.map(q => q.category))
            return Array.from(cats)
        },
    },
})
