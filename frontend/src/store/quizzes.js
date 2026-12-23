import { defineStore } from 'pinia'
import api from '../services/api'

export const useQuizStore = defineStore('quizzes', {
    state: () => ({
        quizzes: [],
        myQuizzes: [],
        categoriesList: [],
        selectedQuiz: null,
        loading: false,
        loadingMine: false,
        error: null,
        filters: {
            category: '',
            difficulty: '',
            q: '',
        },
    }),

    actions: {
        async fetchCategories() {
            try {
                const response = await api.quizzes.getCategories()
                this.categoriesList = response.data || []
            } catch (error) {
                console.error('Failed to fetch categories:', error)
            }
        },

        async fetchQuizzes() {
            this.loading = true
            this.error = null

            try {
                const params = {}
                if (this.filters.category) params.category = this.filters.category
                if (this.filters.difficulty) params.difficulty = this.filters.difficulty
                if (this.filters.q?.trim()) params.q = this.filters.q.trim()

                const response = await api.quizzes.list(params)
                this.quizzes = response.data || []
            } catch (error) {
                this.error = error.response?.data?.error || 'Failed to fetch quizzes'
            } finally {
                this.loading = false
            }
        },

        async fetchMyQuizzes() {
            this.loadingMine = true
            try {
                const response = await api.quizzes.getMine()
                this.myQuizzes = response.data || []
            } catch (error) {
                this.error = error.response?.data?.error || 'Failed to fetch your quizzes'
            } finally {
                this.loadingMine = false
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

        async deleteQuiz(quizId) {
            await api.quizzes.delete(quizId)
            this.myQuizzes = this.myQuizzes.filter((q) => q.id !== quizId)
            this.quizzes = this.quizzes.filter((q) => q.id !== quizId)
        },

        setFilter(filterType, value) {
            this.filters[filterType] = value
            this.fetchQuizzes()
        },

        clearFilters() {
            this.filters.category = ''
            this.filters.difficulty = ''
            this.filters.q = ''
            this.fetchQuizzes()
        },
    },

    getters: {
        categories: (state) => {
            if (state.categoriesList.length > 0) return state.categoriesList
            const cats = new Set(state.quizzes.map((q) => q.category).filter(Boolean))
            return Array.from(cats).sort()
        },
    },
})
