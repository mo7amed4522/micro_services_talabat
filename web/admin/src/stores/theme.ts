import { defineStore } from 'pinia'

export const useThemeStore = defineStore('theme', {
  state: () => ({
    isDark: false,
  }),
  actions: {
    init() {
      const stored = localStorage.getItem('theme')
      this.isDark = stored === 'dark' || (!stored && window.matchMedia('(prefers-color-scheme: dark)').matches)
      this.apply()
    },
    toggle() {
      this.isDark = !this.isDark
      this.apply()
      localStorage.setItem('theme', this.isDark ? 'dark' : 'light')
    },
    apply() {
      document.documentElement.classList.toggle('dark', this.isDark)
    },
  },
})
