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

      <!-- Permission-based UI: Product Management -->
      <div v-if="can('read', 'product')" class="bg-white dark:bg-gray-800 rounded-lg p-6 shadow-sm mb-8">
        <h2 class="text-xl font-semibold mb-4">Products</h2>
        <button @click="loadProducts" class="px-4 py-2 bg-primary text-white rounded hover:bg-primary-dark transition-colors mb-4">
          Load Products
        </button>
        <div v-if="products.length > 0" class="space-y-2">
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
        </div>
        <p v-else class="text-gray-500 dark:text-gray-400">No products loaded. Click "Load Products" to fetch.</p>
      </div>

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
import { ref, onMounted } from 'vue'
import { useAuth } from '@/stores/useAuth'
import { usePermission } from '@/stores/usePermission'
import * as productApi from '@/api/product'

const { user, fetchUser } = useAuth()
const { can, canAny } = usePermission()

const products = ref<any[]>([])
const newProduct = ref({ name: '', sku: '', priceCents: 0, currency: 'USD' })

const loadProducts = async () => {
  try {
    const res = await productApi.listProducts({ page: 1, pageSize: 20 })
    products.value = res.products
  } catch (e) {
    console.error('Failed to load products', e)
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

onMounted(() => {
  fetchUser()
})
</script>
