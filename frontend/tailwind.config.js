/** @type {import('tailwindcss').Config} */
export default {
  content: ['./src/**/*.{html,js,svelte,ts}'],
  theme: {
    extend: {
      colors: {
        "primary": "#8d4b00",
        "primary-container": "#b15f00",
        "primary-fixed": "#ffdcc3",
        "surface": "#fff8f5",
        "surface-container-lowest": "#ffffff",
        "surface-container-low": "#fcf2eb",
        "surface-container": "#f6ece6",
        "surface-container-high": "#f0e6e0",
        "on-surface": "#1f1b17",
        "on-surface-variant": "#554336",
        "outline-variant": "#dbc2b0",
        "amber-brand": "#d97706",
        "amber-light": "#fef3c7",
        "amber-dark": "#b45309",
        "emerald-success": "#15803d",
        "emerald-bg": "#dcfce7",
        secondary: {
          DEFAULT: '#0F172A',
          muted: '#64748B',
        },
        qris: '#0284C7',
        transfer: '#7C3AED',
      },
      fontFamily: {
        sans: ['Plus Jakarta Sans', 'Inter', 'system-ui', 'sans-serif'],
        mono: ['JetBrains Mono', 'monospace'],
      },
      borderRadius: {
        'card': '18px',
        'sheet': '28px',
      }
    },
  },
  plugins: [],
}
