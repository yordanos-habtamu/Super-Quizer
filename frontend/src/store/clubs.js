import { defineStore } from 'pinia'
import api from '../services/api'

export const useClubsStore = defineStore('clubs', {
    state: () => ({
        myClubs: [],
        publicClubs: [],
        currentClub: null,
        members: [],
        clubLeaderboard: [],
        clubQuizzes: [],
        loading: false,
        error: null,
    }),

    actions: {
        async fetchMyClubs() {
            this.loading = true
            try {
                const response = await api.clubs.getMine()
                this.myClubs = response.data || []
            } catch (error) {
                this.error = error.response?.data?.error || 'Failed to load your clubs'
            } finally {
                this.loading = false
            }
        },

        async fetchPublicClubs(search = '') {
            this.loading = true
            try {
                const params = search.trim() ? { q: search.trim() } : {}
                const response = await api.clubs.list(params)
                this.publicClubs = response.data || []
            } catch (error) {
                this.error = error.response?.data?.error || 'Failed to load clubs'
            } finally {
                this.loading = false
            }
        },

        async fetchClubDetail(clubId) {
            this.loading = true
            this.error = null
            try {
                const [clubRes, membersRes, lbRes, quizzesRes] = await Promise.all([
                    api.clubs.get(clubId),
                    api.clubs.getMembers(clubId),
                    api.leaderboards.club(clubId, 50),
                    api.clubs.getQuizzes(clubId),
                ])
                this.currentClub = clubRes.data
                this.members = membersRes.data || []
                this.clubLeaderboard = lbRes.data || []
                this.clubQuizzes = quizzesRes.data || []
            } catch (error) {
                this.error = error.response?.data?.error || 'Failed to load club details'
                throw error
            } finally {
                this.loading = false
            }
        },

        async createClub(clubData) {
            const response = await api.clubs.create(clubData)
            await this.fetchMyClubs()
            return response.data
        },

        async joinClub(clubId) {
            await api.clubs.join(clubId)
            await Promise.all([this.fetchMyClubs(), this.fetchPublicClubs()])
        },

        async joinByCode(code) {
            const response = await api.clubs.joinByCode(code)
            await this.fetchMyClubs()
            return response.data
        },

        async leaveClub(clubId) {
            await api.clubs.leave(clubId)
            this.myClubs = this.myClubs.filter((c) => c.id !== clubId)
        },

        async deleteClub(clubId) {
            await api.clubs.delete(clubId)
            this.myClubs = this.myClubs.filter((c) => c.id !== clubId)
            this.publicClubs = this.publicClubs.filter((c) => c.id !== clubId)
        },
    },
})
