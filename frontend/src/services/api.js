import axios from 'axios'

const API_BASE_URL = 'http://localhost:7000/api/v1'

// Create axios instance with default config
const api = axios.create({
    baseURL: API_BASE_URL,
    headers: {
        'Content-Type': 'application/json',
    },
})

// Add auth token to requests
api.interceptors.request.use((config) => {
    const token = localStorage.getItem('auth_token')
    if (token) {
        config.headers.Authorization = `Bearer ${token}`
    }
    return config
})

// API methods
export default {
    // Auth (already used by auth store)
    auth: {
        register: (username, email, password) =>
            api.post('/auth/register', { username, email, password }),
        login: (email, password) =>
            api.post('/auth/login', { email, password }),
        getMe: () => api.get('/users/me'),
    },

    // Users
    users: {
        getProfile: (userId) => api.get(`/users/${userId}`),
        updateProfile: (updates) => api.put('/users/profile', updates),
        getStats: () => api.get('/users/stats'),
    },

    // Friends
    friends: {
        sendRequest: (username) => api.post('/friends/request', { username }),
        acceptRequest: (requestId) => api.post(`/friends/accept/${requestId}`),
        getList: () => api.get('/friends'),
        getPending: () => api.get('/friends/pending'),
        remove: (friendshipId) => api.delete(`/friends/${friendshipId}`),
    },

    // Quizzes
    quizzes: {
        create: (quizData) => api.post('/quizzes', quizData),
        get: (quizId) => api.get(`/quizzes/${quizId}`),
        list: (params = {}) => api.get('/quizzes', { params }),
        getMine: () => api.get('/quizzes/mine'),
        delete: (quizId) => api.delete(`/quizzes/${quizId}`),
    },

    // Clubs
    clubs: {
        create: (clubData) => api.post('/clubs', clubData),
        get: (clubId) => api.get(`/clubs/${clubId}`),
        join: (clubId) => api.post(`/clubs/${clubId}/join`),
        leave: (clubId) => api.delete(`/clubs/${clubId}/leave`),
        getMembers: (clubId) => api.get(`/clubs/${clubId}/members`),
        getMine: () => api.get('/clubs/mine'),
    },

    // Leaderboards
    leaderboards: {
        global: (limit = 50) => api.get('/leaderboard/global', { params: { limit } }),
        club: (clubId, limit = 50) => api.get(`/leaderboard/club/${clubId}`, { params: { limit } }),
        friends: (limit = 50) => api.get('/leaderboard/friends', { params: { limit } }),
    },

    // Gamification
    achievements: {
        getAll: () => api.get('/achievements'),
    },

    streaks: {
        get: () => api.get('/streaks'),
    },
}
