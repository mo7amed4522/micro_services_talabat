'use client'

import { useState, useEffect } from 'react'
import * as productApi from '@/api/product'

export default function Home() {
  const [isDark, setIsDark] = useState(false)
  const [user, setUser] = useState<{ subject: string; role: string } | null>(null)
  const [isLoading, setIsLoading] = useState(true)
  const [products, setProducts] = useState<any[]>([])
  const [isProductsLoading, setIsProductsLoading] = useState(false)
  const [productsError, setProductsError] = useState<string | null>(null)

  useEffect(() => {
    const stored = localStorage.getItem('theme')
    const dark = stored === 'dark' || (!stored && window.matchMedia('(prefers-color-scheme: dark)').matches)
    setIsDark(dark)
    document.documentElement.classList.toggle('dark', dark)

    const token = localStorage.getItem('access_token')
    if (token) {
      fetch('/api/v1/me', { headers: { Authorization: `Bearer ${token}` } })
        .then((res) => res.json())
        .then((data) => setUser({ subject: data.subject, role: data.role }))
        .catch(() => setUser(null))
        .finally(() => setIsLoading(false))
    } else {
      setIsLoading(false)
    }
  }, [])

  const loadProducts = async () => {
    setIsProductsLoading(true)
    setProductsError(null)
    try {
      const res = await productApi.listProducts({ page: 1, pageSize: 20 })
      setProducts(res.products || [])
    } catch (e: any) {
      setProductsError(e.message || 'Failed to load products')
      console.error('Failed to load products', e)
    } finally {
      setIsProductsLoading(false)
    }
  }

  const toggle = () => {
    setIsDark((prev) => {
      const next = !prev
      document.documentElement.classList.toggle('dark', next)
      localStorage.setItem('theme', next ? 'dark' : 'light')
      return next
    })
  }

  const can = (action: 'create' | 'read' | 'update' | 'delete', resource: string): boolean => {
    if (!user?.role) return false
    if (user.role === 'admin') return true
    if (user.role === 'customer' && resource === 'product' && action === 'read') return true
    return false
  }

  return (
    <main className="min-h-screen p-6">
      <div className="max-w-4xl mx-auto">
        <h1 className="text-3xl font-bold mb-6">Talabat Public</h1>

        {isLoading ? (
          <p>Loading...</p>
        ) : (
          <>
            {can('read', 'product') && (
              <div className="bg-white dark:bg-gray-800 rounded-lg p-6 shadow-sm mb-8">
                <p className="text-gray-600 dark:text-gray-300 mb-4">Browse products</p>
                <button onClick={loadProducts} disabled={isProductsLoading} className="px-4 py-2 bg-primary text-white rounded hover:bg-primary-dark transition-colors disabled:opacity-50">
                  {isProductsLoading ? 'Loading...' : 'Load Products'}
                </button>

                {/* Loading state */}
                {isProductsLoading && (
                  <div className="flex justify-center items-center py-8">
                    <span className="animate-spin text-gray-500 dark:text-gray-400">Loading...</span>
                  </div>
                )}

                {/* Error state */}
                {productsError && (
                  <div className="bg-red-100 dark:bg-red-900 rounded-lg p-4 mt-4">
                    <p className="text-red-700 dark:text-red-300">Failed to load products: {productsError}</p>
                    <button onClick={loadProducts} className="mt-2 px-4 py-2 bg-primary text-white rounded hover:bg-primary-dark transition-colors">
                      Retry
                    </button>
                  </div>
                )}

                {/* Empty state */}
                {!isProductsLoading && !productsError && products.length === 0 && (
                  <div className="text-center py-8">
                    <p className="text-gray-500 dark:text-gray-400">No products found.</p>
                  </div>
                )}

                {/* Success state with data */}
                {!isProductsLoading && !productsError && products.length > 0 && (
                  <div className="mt-4 space-y-2">
                    {products.map((p: any) => (
                      <div key={p.id} className="p-3 bg-gray-50 dark:bg-gray-700 rounded">
                        <span className="font-medium">{p.name}</span>
                        <span className="text-sm text-gray-500 dark:text-gray-400 ml-2">({p.sku})</span>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            )}

            {!user && (
              <div className="bg-gray-100 dark:bg-gray-700 rounded-lg p-6 text-center">
                <p>Please log in to access features.</p>
              </div>
            )}
          </>
        )}

        <button onClick={toggle} className="px-4 py-2 bg-primary text-white rounded hover:bg-primary-dark transition-colors">
          Toggle Dark Mode
        </button>
      </div>
    </main>
  )
}
