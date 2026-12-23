import axios from 'axios'

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:7000/api/v1'

const api = axios.create({
    baseURL: API_BASE_URL,
    headers: {
        'Content-Type': 'application/json',
    },
})

api.interceptors.request.use((config) => {
    const token = localStorage.getItem('auth_token')
    if (token) {
        config.headers.Authorization = `Bearer ${token}`
    }
    return config
})

api.interceptors.response.use(
    (response) => response,
    (error) => {
        const status = error.response?.status
        const reqUrl = error.config?.url || ''
        const isAuthEndpoint =
            reqUrl.includes('/auth/login') ||
            reqUrl.includes('/auth/register') ||
            reqUrl.includes('/auth/oauth') ||
            reqUrl.includes('/auth/providers')

        if (status === 401 && !isAuthEndpoint) {
            localStorage.removeItem('auth_token')
            localStorage.removeItem('user')
            if (window.location.pathname !== '/login' && window.location.pathname !== '/register') {
                window.location.href = '/login'
            }
        }
        return Promise.reject(error)
    }
)

export default {
    auth: {
        register: (username, email, password) =>
            api.post('/auth/register', { username, email, password }),
        login: (email, password) =>
            api.post('/auth/login', { email, password }),
        getProviders: () => api.get('/auth/providers'),
        getOAuthStartUrl: (provider) => {
            const origin = encodeURIComponent(window.location.origin)
            return `${API_BASE_URL}/auth/oauth/${provider}?origin=${origin}`
        },
        exchangeOAuthTicket: (ticket) =>
            api.post('/auth/oauth/exchange', { ticket }),
        getMe: () => api.get('/users/me'),
    },

    users: {
        getProfile: (userId) => api.get(`/users/${userId}`),
        getPublicStats: (userId) => api.get(`/users/${userId}/stats`),
        getPublicAchievements: (userId) => api.get(`/users/${userId}/achievements`),
        updateProfile: (updates) => api.put('/users/profile', updates),
        changePassword: (currentPassword, newPassword) =>
            api.put('/users/password', {
                current_password: currentPassword,
                new_password: newPassword,
            }),
        startLinkOAuth: (provider) =>
            api.post(`/users/me/oauth/${provider}/start`, { origin: window.location.origin }),
        unlinkOAuth: (provider) =>
            api.delete(`/users/me/oauth/${provider}`),
        getStats: () => api.get('/users/stats'),
        getAnalytics: () => api.get('/users/analytics'),
    },

    friends: {
        sendRequest: (username) => api.post('/friends/request', { username }),
        acceptRequest: (requestId) => api.post(`/friends/accept/${requestId}`),
        getList: () => api.get('/friends'),
        getPending: () => api.get('/friends/pending'),
        getBlocked: () => api.get('/friends/blocked'),
        block: (userId) => api.post(`/friends/block/${userId}`),
        unblock: (userId) => api.delete(`/friends/block/${userId}`),
        remove: (friendshipId) => api.delete(`/friends/${friendshipId}`),
    },

    quizzes: {
        create: (quizData) => api.post('/quizzes', quizData),
        update: (quizId, quizData) => api.put(`/quizzes/${quizId}`, quizData),
        get: (quizId) => api.get(`/quizzes/${quizId}`),
        getForManage: (quizId) => api.get(`/quizzes/${quizId}/manage`),
        list: (params = {}) => api.get('/quizzes', { params }),
        getCategories: () => api.get('/quizzes/categories'),
        getMine: () => api.get('/quizzes/mine'),
        delete: (quizId) => api.delete(`/quizzes/${quizId}`),
    },

    clubs: {
        create: (clubData) => api.post('/clubs', clubData),
        list: (params = {}) => api.get('/clubs', { params }),
        get: (clubId) => api.get(`/clubs/${clubId}`),
        update: (clubId, clubData) => api.put(`/clubs/${clubId}`, clubData),
        delete: (clubId) => api.delete(`/clubs/${clubId}`),
        join: (clubId) => api.post(`/clubs/${clubId}/join`),
        joinByCode: (inviteCode) => api.post('/clubs/join-code', { invite_code: inviteCode }),
        leave: (clubId) => api.delete(`/clubs/${clubId}/leave`),
        getMembers: (clubId) => api.get(`/clubs/${clubId}/members`),
        updateMemberRole: (clubId, userId, role) =>
            api.put(`/clubs/${clubId}/members/${userId}/role`, { role }),
        removeMember: (clubId, userId) =>
            api.delete(`/clubs/${clubId}/members/${userId}`),
        getQuizzes: (clubId) => api.get(`/clubs/${clubId}/quizzes`),
        generateQuiz: (clubId, payload) => api.post(`/clubs/${clubId}/quizzes/generate`, payload),
        generateQuizFromDocument: (clubId, formData) =>
            api.post(`/clubs/${clubId}/quizzes/generate`, formData, {
                headers: { 'Content-Type': undefined },
            }),
        getMine: () => api.get('/clubs/mine'),
    },

    leaderboards: {
        global: (limit = 50) => api.get('/leaderboard/global', { params: { limit } }),
        seasonal: (season = '', limit = 50) =>
            api.get('/leaderboard/seasonal', { params: { season, limit } }),
        seasons: () => api.get('/seasons'),
        club: (clubId, limit = 50) => api.get(`/leaderboard/club/${clubId}`, { params: { limit } }),
        friends: (limit = 50) => api.get('/leaderboard/friends', { params: { limit } }),
    },

    achievements: {
        getAll: () => api.get('/achievements'),
    },

    streaks: {
        get: () => api.get('/streaks'),
    },

    matches: {
        getActive: () => api.get('/matches/active'),
        getHistory: (limit = 20, offset = 0) =>
            api.get('/users/matches', { params: { limit, offset } }),
        getDetail: (matchId) => api.get(`/matches/${matchId}`),
        createShare: (matchId, payload) =>
            api.post(`/matches/${matchId || 0}/share`, payload),
    },

    llm: {
        listKeys: () => api.get('/llm/keys'),
        saveKey: (provider, apiKey, defaultModel = '') =>
            api.post('/llm/keys', {
                provider,
                api_key: apiKey,
                default_model: defaultModel,
            }),
        deleteKey: (provider) => api.delete(`/llm/keys/${provider}`),
        generateQuiz: (payload) => api.post('/llm/generate', payload),
        generateQuizFromDocument: (formData) =>
            api.post('/llm/generate', formData, {
                headers: { 'Content-Type': undefined },
            }),
    },

    admin: {
        getOverview: () => api.get('/admin/overview'),
        listUsers: (q = '', limit = 50) => api.get('/admin/users', { params: { q, limit } }),
        setUserAdmin: (userId, isAdmin) =>
            api.put(`/admin/users/${userId}/admin`, { is_admin: isAdmin }),
        listQuizzes: (q = '', limit = 50) => api.get('/admin/quizzes', { params: { q, limit } }),
        deleteQuiz: (quizId) => api.delete(`/admin/quizzes/${quizId}`),
        listClubs: () => api.get('/admin/clubs'),
    },
}
