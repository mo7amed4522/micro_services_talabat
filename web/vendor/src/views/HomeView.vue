<template>
  <div class="min-h-screen p-6">
    <div class="max-w-2xl mx-auto">
      <h1 class="text-3xl font-bold mb-6">Talabat Vendor</h1>
      <div class="bg-white dark:bg-gray-800 rounded-lg p-6 shadow-sm mb-8">
        <p class="text-gray-600 dark:text-gray-300 mb-4">
          Welcome to the admin dashboard
        </p>
        <button
          @click="theme.toggle()"
          class="px-4 py-2 bg-primary text-white rounded hover:bg-primary-dark transition-colors"
        >
          Toggle Dark Mode
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useThemeStore } from '@/stores/theme'

const theme = useThemeStore()
</script>
