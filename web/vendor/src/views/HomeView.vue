<template>
  <div class="min-h-screen p-6">
    <div class="max-w-4xl mx-auto">
      <h1 class="text-3xl font-bold mb-6">Talabat Vendor</h1>

      <!-- JWT Metadata Display -->
      <div v-if="user" class="bg-blue-50 dark:bg-blue-900 rounded-lg p-4 mb-6">
        <p class="text-sm text-gray-600 dark:text-gray-300">
          Logged in as: <strong>{{ user.subject }}</strong> (role: {{ user.role }})
        </p>
      </div>

      <!-- Products Section with loading/empty/error/retry states -->
      <section class="bg-white dark:bg-gray-800 rounded-lg p-6 shadow-sm mb-8">
        <h2 class="text-xl font-semibold mb-4">Products</h2>

        <!-- Loading state -->
        <div v-if="isLoading" class="flex justify-center items-h py-8">
          <span class="animate-spin text-gray-500 dark:text-gray-400">Loading products...</span>
        </div>

        <!-- Empty state -->
        <div v-else-if="products.length === 0" class="text-center py-8">
          <svg class="w-12 h-12 mx-auto mb-4 text-gray-400 dark:text-gray-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path class="opacity-50" d="M20 20v-6l4-4-4-4v-6m0 0H5a2 2 0 00-2 2v1a2 2 0 002 2h14a2 2 0 002-2v-1a2 2 0 00-2-2zm-8 2c5 5 8 8 8 8s-3 3-3 3-5-5-5-5 3-3 3-3m8-6V7c0-2.207-1.793-4-4-4s-4 1.793-4 4v2c0 1.326.533 2.61 1.414 3.586M7 3c2.15 0 4 .813 5 2.126V7c0 1.218-.336 2.438-.918 3.489l.008.046c-.805 1.351-2.19 2.724-4.06 3.563l-.016-.005c-.575-.648-1.426-1.13-2.73-1.388M7 3v2m4 12c1.66 0 3.03-.813 4.23-2.09a5.986 5.986 0 01.88-2.47l-.007-.027c0-1.218-.336-2.438-.918-3.489l-.008-.046a2.973 2.973 0 01-.615-1.105l-.013-.003c-.575-.16-1.075-.227-1.56-.133l-.006.004c-.007 0-.014 0-.021 0M17 15l2.5-6.5L15 7l-2.5 6.5m4 0h2m0-8l2.5 6.5L21 17l-2.5-6.5" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>
            <circle class="opacity-20" cx="12" cy="12" r="10"/>
          </svg>
          <p class="text-gray-500 dark:text-gray-400 mt-4">No products loaded. Click "Refresh" to try again.</p>
        </div>

        <!-- Error state -->
        <div v-else-if="error" class="bg-red-100 dark:bg-red-900 rounded-lg p-6 mb-8">
          <p class="text-red-700 dark:text-red-300">Failed to load products: {{ error.message }}</p>
          <button @click="retryLoad" class="mt-4 px-4 py-2 bg-primary text-white rounded hover:bg-primary-dark transition-colors">
            Retry
          </button>
        </div>

        <!-- Success state with data -->
        <div v-else class="mt-6 space-y-4">
          <div v-for="p in products" :key="p.id" class="flex items-center justify-between p-3 bg-gray-50 dark:bg-gray-700 rounded">
            <div>
              <span class="font-medium">{{ p.name }}</span>
              <span class="text-sm text-gray-500 dark:text-gray-400 ml-2">({{ p.sku }})</span>
            </div>
            <div class="flex gap-2">
              <button v-if="can('update', 'product')" @click="editProduct(p)" class="px-2 py-1 text-sm bg-yellow-500 text-white rounded">Edit</button>
              <button v-if="can('delete', 'product')" @click="removeProduct(p.id)" class="px-2 py-1 text-sm bg-red-500 text-white rounded">Delete</button>
            </div>
          </div>

          <!-- Pagination controls -->
          <div class="flex justify-between mt-6">
            <span class="text-sm text-gray-500 dark:text-gray-400">
              Page {{ currentPage }} of {{ totalPages }}
            </span>
            <div class="flex gap-2">
              <button @click="prevPage" :disabled="currentPage <= 1" class="px-3 py-1 text-sm bg-gray-200 dark:bg-gray-600 rounded hover:bg-gray-300 dark:hover:bg-gray-500 transition-colors">Prev</button>
              <button @click="nextPage" :disabled="currentPage >= totalPages" class="px-3 py-1 text-sm bg-gray-200 dark:bg-gray-600 rounded hover:bg-gray-300 dark:hover:bg-gray-500 transition-colors">Next</button>
            </div>
          </div>
        </div>
      </section>

      <!-- Permission-based UI: Create Product -->
      <div v-if="can('create', 'product')" class="bg-white dark:bg-gray-800 rounded-lg p-6 shadow-sm mb-8">
        <h2 class="text-xl font-semibold mb-4">Create Product</h2>
        <form @submit.prevent="createNewProduct" class="space-y-4">
          <input v-model="newProduct.name" placeholder="Name" class="w-full px-3 py-2 border rounded dark:bg-gray-700 dark:border-gray-600" />
          <input v-model="newProduct.sku" placeholder="SKU" class="w-full px-3 py-2 border rounded dark:bg-gray-700 dark:border-gray-600" />
          <input v-model.number="newProduct.priceCents" placeholder="Price (cents)" type="number" class="w-full px-3 py-2 border rounded dark:bg-gray-700 dark:border-gray-600" />
          <input v-model="newProduct.currency" placeholder="Currency" class="w-full px-3 py-2 border rounded dark:bg-gray-700 dark:border-gray-600" />
          <button type="submit" class="px-4 py-2 bg-green-500 text-white rounded hover:bg-green-600 transition-colors">
            Create
          </button>
        </form>
      </div>

      <div v-if="!canAny()" class="bg-gray-100 dark:bg-gray-700 rounded-lg p-6 text-center">
        <p>You don't have permission to perform any actions.</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { useAuth } from '@/stores/useAuth'
import { usePermission } from '@/stores/usePermission'
import * as productApi from '@/api/product'

const { user, fetchUser } = useAuth()
const { can, canAny } = usePermission()

const products = ref<any[]>([])
const newProduct = ref({ name: '', sku: '', priceCents: 0, currency: 'USD' })
const currentPage = ref(1)
const totalPages = ref(1)
const isLoading = ref(false)
const error = ref<string | null>(null)

const loadProducts = async () => {
  isLoading.value = true
  error.value = null
  try {
    const res = await productApi.listProducts({ page: currentPage.value, pageSize: 20 })
    products.value = res.products || []
    currentPage.value = res.page || 1
    totalPages.value = res.totalPages || 1
  } catch (e: any) {
    error.value = e.response?.data?.message || e.message || 'Failed to load products'
    console.error('Failed to load products', e)
  } finally {
    isLoading.value = false
  }
}

const retryLoad = () => {
  loadProducts()
}

const editProduct = (p: any) => {
  console.log('Edit product', p)
}

const removeProduct = async (id: string) => {
  try {
    await productApi.deleteProduct(id)
    await loadProducts()
  } catch (e) {
    console.error('Failed to delete product', e)
  }
}

const createNewProduct = async () => {
  try {
    await productApi.createProduct({
      name: newProduct.value.name,
      sku: newProduct.value.sku,
      priceCents: newProduct.value.priceCents,
      currency: newProduct.value.currency,
    } as any)
    await loadProducts()
  } catch (e) {
    console.error('Failed to create product', e)
  }
}

onMounted(() => {
  fetchUser()
  loadProducts()
})
</script>
