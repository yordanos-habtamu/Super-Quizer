import {
    Rocket,
    Crown,
    Brain,
    Flame,
    Zap,
    Gamepad2,
    Bird,
    Shield,
} from 'lucide-vue-next'

export const AVATAR_PRESETS = [
    { id: 'preset:rocket', icon: Rocket, label: 'Rocket', bg: 'bg-grape text-white' },
    { id: 'preset:crown', icon: Crown, label: 'Crown', bg: 'bg-lemon text-ink' },
    { id: 'preset:brain', icon: Brain, label: 'Brain', bg: 'bg-buzzer text-ink' },
    { id: 'preset:flame', icon: Flame, label: 'Flame', bg: 'bg-lemon text-ink' },
    { id: 'preset:bolt', icon: Zap, label: 'Bolt', bg: 'bg-sky text-ink' },
    { id: 'preset:alien', icon: Gamepad2, label: 'Gamer', bg: 'bg-mint text-ink' },
    { id: 'preset:owl', icon: Bird, label: 'Owl', bg: 'bg-sky text-ink' },
    { id: 'preset:dragon', icon: Shield, label: 'Champion', bg: 'bg-mint text-ink' },
]
