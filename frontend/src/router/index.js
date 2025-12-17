import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../store/auth'

const router = createRouter({
    history: createWebHistory(import.meta.env.BASE_URL),
    routes: [
        {
            path: '/',
            redirect: '/login'
        },
        {
            path: '/login',
            name: 'Login',
            component: () => import('../views/LoginView.vue'),
            beforeEnter: (to, from, next) => {
                const authStore = useAuthStore()
                if (authStore.isAuthenticated) {
                    next('/dashboard')
                } else {
                    next()
                }
            }
        },
        {
            path: '/register',
            name: 'Register',
            component: () => import('../views/RegisterView.vue'),
            beforeEnter: (to, from, next) => {
                const authStore = useAuthStore()
                if (authStore.isAuthenticated) {
                    next('/dashboard')
                } else {
                    next()
                }
            }
        },
        {
            path: '/dashboard',
            name: 'Dashboard',
            component: () => import('../views/DashboardView.vue'),
            meta: { requiresAuth: true }
        },
        {
            path: '/quizzes',
            name: 'Quizzes',
            component: () => import('../views/QuizzesView.vue'),
            meta: { requiresAuth: true }
        },
        {
            path: '/matchmaking/:quizId',
            name: 'Matchmaking',
            component: () => import('../views/MatchmakingView.vue'),
            meta: { requiresAuth: true }
        },
        {
            path: '/game/:matchId',
            name: 'Game',
            component: () => import('../views/GameView.vue'),
            meta: { requiresAuth: true }
        },
        {
            path: '/friends',
            name: 'Friends',
            component: () => import('../views/FriendsView.vue'),
            meta: { requiresAuth: true }
        },
        {
            path: '/leaderboard',
            name: 'Leaderboard',
            component: () => import('../views/LeaderboardView.vue'),
            meta: { requiresAuth: true }
        },
        {
            path: '/results/:matchId',
            name: 'Results',
            component: () => import('../views/ResultsView.vue'),
            meta: { requiresAuth: true }
        }
    ]
})

// Navigation guard for authentication
router.beforeEach((to, from, next) => {
    const token = localStorage.getItem('auth_token')

    if (to.meta.requiresAuth && !token) {
        next('/login')
    } else if ((to.path === '/login' || to.path === '/register') && token) {
        next('/dashboard')
    } else {
        next()
    }
})

export default router
