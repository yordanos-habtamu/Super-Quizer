import { createRouter, createWebHistory } from 'vue-router'
import AppLayout from '../components/AppLayout.vue'

const router = createRouter({
    history: createWebHistory(import.meta.env.BASE_URL),
    routes: [
        {
            path: '/',
            redirect: '/dashboard',
        },
        {
            path: '/login',
            name: 'Login',
            component: () => import('../views/LoginView.vue'),
        },
        {
            path: '/register',
            name: 'Register',
            component: () => import('../views/RegisterView.vue'),
        },
        {
            path: '/auth/callback',
            name: 'AuthCallback',
            component: () => import('../views/AuthCallbackView.vue'),
        },
        // Authenticated pages wrapped in the persistent AppLayout navbar
        {
            path: '/',
            component: AppLayout,
            meta: { requiresAuth: true },
            children: [
                {
                    path: 'dashboard',
                    name: 'Dashboard',
                    component: () => import('../views/DashboardView.vue'),
                },
                {
                    path: 'quizzes',
                    name: 'Quizzes',
                    component: () => import('../views/QuizzesView.vue'),
                },
                {
                    path: 'quizzes/new',
                    name: 'QuizCreate',
                    component: () => import('../views/QuizEditorView.vue'),
                },
                {
                    path: 'quizzes/:id/edit',
                    name: 'QuizEdit',
                    component: () => import('../views/QuizEditorView.vue'),
                },
                {
                    path: 'lobby',
                    name: 'LobbyHome',
                    component: () => import('../views/LobbyView.vue'),
                },
                {
                    path: 'lobby/:code',
                    name: 'LobbyRoom',
                    component: () => import('../views/LobbyView.vue'),
                },
                {
                    path: 'clubs',
                    name: 'Clubs',
                    component: () => import('../views/ClubsView.vue'),
                },
                {
                    path: 'clubs/:id',
                    name: 'ClubDetail',
                    component: () => import('../views/ClubDetailView.vue'),
                },
                {
                    path: 'friends',
                    name: 'Friends',
                    component: () => import('../views/FriendsView.vue'),
                },
                {
                    path: 'leaderboard',
                    name: 'Leaderboard',
                    component: () => import('../views/LeaderboardView.vue'),
                },
                {
                    path: 'history',
                    name: 'MatchHistory',
                    component: () => import('../views/MatchHistoryView.vue'),
                },
                {
                    path: 'history/:id',
                    name: 'MatchDetail',
                    component: () => import('../views/MatchDetailView.vue'),
                },
                {
                    path: 'achievements',
                    name: 'Achievements',
                    component: () => import('../views/AchievementsView.vue'),
                },
                {
                    path: 'profile',
                    name: 'Profile',
                    component: () => import('../views/ProfileView.vue'),
                },
                {
                    path: 'users/:id',
                    name: 'UserProfile',
                    component: () => import('../views/ProfileView.vue'),
                },
                {
                    path: 'admin',
                    name: 'AdminDashboard',
                    component: () => import('../views/AdminView.vue'),
                    meta: { requiresAdmin: true },
                },
            ],
        },
        // Full-screen distraction-free gameplay views
        {
            path: '/matchmaking/:quizId',
            name: 'Matchmaking',
            component: () => import('../views/MatchmakingView.vue'),
            meta: { requiresAuth: true },
        },
        {
            path: '/game/:matchId',
            name: 'Game',
            component: () => import('../views/GameView.vue'),
            meta: { requiresAuth: true },
        },
        {
            path: '/results/:matchId',
            name: 'Results',
            component: () => import('../views/ResultsView.vue'),
            meta: { requiresAuth: true },
        },
        // 404 Catch-All
        {
            path: '/:pathMatch(.*)*',
            name: 'NotFound',
            component: () => import('../views/NotFoundView.vue'),
        },
    ],
})

router.beforeEach((to, from, next) => {
    const token = localStorage.getItem('auth_token')
    const requiresAuth = to.matched.some((record) => record.meta.requiresAuth)
    const requiresAdmin = to.matched.some((record) => record.meta.requiresAdmin)

    if (requiresAuth && !token) {
        next('/login')
    } else if (requiresAdmin) {
        try {
            const storedUser = JSON.parse(localStorage.getItem('user') || 'null')
            if (storedUser?.is_admin) {
                next()
            } else {
                next('/dashboard')
            }
        } catch {
            next('/dashboard')
        }
    } else if ((to.path === '/login' || to.path === '/register') && token) {
        next('/dashboard')
    } else {
        next()
    }
})

export default router
