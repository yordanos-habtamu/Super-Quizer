/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{vue,js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        grape: {
          DEFAULT: '#3B1E8F',
          dark: '#261162',
          light: '#5230B3',
        },
        buzzer: {
          DEFAULT: '#FF4F8B',
          dark: '#C92B63',
          soft: '#FFE3ED',
        },
        lemon: {
          DEFAULT: '#FFD43B',
          dark: '#C99E10',
          soft: '#FFF5CC',
        },
        mint: {
          DEFAULT: '#2ED6A1',
          dark: '#199F75',
          soft: '#D9F9EE',
        },
        sky: {
          DEFAULT: '#4CC3FF',
          dark: '#1C8FC9',
          soft: '#DFF4FF',
        },
        ink: {
          DEFAULT: '#1E1240',
          muted: '#645A82',
          subtle: '#8A81A6',
        },
        canvas: '#F5F3FF',
        lavender: {
          DEFAULT: '#EBE8F7',
          soft: '#F2F0FA',
          border: '#E1DCF2',
        },
      },
      fontFamily: {
        sans: ['"Bricolage Grotesque"', 'ui-sans-serif', 'system-ui', 'sans-serif'],
      },
    },
  },
  plugins: [],
}
