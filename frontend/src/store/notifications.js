import { defineStore } from 'pinia'

let nextToastId = 1

export const useNotificationStore = defineStore('notifications', {
    state: () => ({
        toasts: [],
    }),

    actions: {
        addToast({ title = '', message = '', type = 'info', icon = '', duration = 4500 }) {
            const id = nextToastId++
            this.toasts.push({ id, title, message, type, icon })

            if (duration > 0) {
                setTimeout(() => {
                    this.removeToast(id)
                }, duration)
            }
            return id
        },

        success(message, title = 'Success') {
            return this.addToast({ title, message, type: 'success' })
        },

        error(message, title = 'Error') {
            return this.addToast({ title, message, type: 'error' })
        },

        achievement(ach) {
            return this.addToast({
                title: `Achievement Unlocked: ${ach.name}`,
                message: `${ach.description}${ach.xp_reward ? ` (+${ach.xp_reward} XP)` : ''}`,
                type: 'achievement',
                icon: ach.name || '',
                duration: 6000,
            })
        },

        removeToast(id) {
            this.toasts = this.toasts.filter((t) => t.id !== id)
        },
    },
})
