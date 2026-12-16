<template>
  <div class="min-h-screen p-6" :class="{ 'dark': user?.role === 'admin' }">
    <div class="max-w-2xl mx-auto">
      <h1 class="text-3xl font-bold mb-6">Talabat Vendor</h1>

      <!-- Permission-based UI -->
      <div v-if="can('create', 'product')" class="bg-white dark:bg-gray-800 rounded-lg p-6 shadow-sm mb-8">
        <p class="text-gray-600 dark:text-gray-300 mb-4">
          Create product (admin only)
        </p>
        <button @click="createProduct" class="px-4 py-2 bg-primary text-white rounded hover:bg-primary-dark transition-colors">
          Create Product
        </button>
      </div>

      <div v-if="can('read', 'product')" class="bg-white dark:bg-gray-800 rounded-lg p-6 shadow-sm mb-8">
        <p class="text-gray-600 dark:text-gray-300 mb-4">
          View products (requires read permission)
        </p>
        <button @click="viewProducts" class="px-4 py-2 bg-primary text-white rounded hover:bg-primary-dark transition-colors">
          View Products
        </button>
      </div>

      <div v-if="can('update', 'product')" class="bg-white dark:bg-gray-800 rounded-lg p-6 shadow-sm mb-8">
        <p class="text-gray-600 dark:text-gray-300 mb-4">
          Update product (admin only)
        </p>
        <button @click="updateProduct" class="px-4 py-2 bg-primary text-white rounded hover:bg-primary-dark transition-colors">
          Update Product
        </button>
      </div>

      <div v-if="can('delete', 'product')" class="bg-white dark:bg-gray-800 rounded-lg p-6 shadow-sm mb-8">
        <p class="text-gray-600 dark:text-gray-300 mb-4">
          Delete product (admin only)
        </p>
        <button @click="deleteProduct" class="px-4 py-2 bg-primary text-white rounded hover:bg-primary-dark transition-colors">
          Delete Product
        </button>
      </div>

      <div v-if="can('read', 'dashboard')" class="bg-white dark:bg-gray-800 rounded-lg p-6 shadow-sm mb-8">
        <p class="text-gray-600 dark:text-gray-300 mb-4">
          View dashboards
        </p>
        <button @click="viewDashboards" class="px-4 py-2 bg-primary text-white rounded hover:bg-primary-dark transition-colors">
          View Dashboards
        </button>
      </div>

      <div v-if="!canAny()" class="bg-gray-100 dark:bg-gray-700 rounded-lg p-6 text-center">
        <p>You don't have permission to perform any actions.</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAuth } from '@/stores/useAuth'
import { usePermission } from '@/stores/usePermission'

const { token, user, isLoading, fetchUser } = useAuth()
const { can, canAny } = usePermission()

onMounted(() => {
  fetchUser()
})
</script>
