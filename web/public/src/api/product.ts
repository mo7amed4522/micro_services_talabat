import type { Product, ListProductsResponse } from '../gen/product_pb'

const GATEWAY_URL = process.env.NEXT_PUBLIC_GATEWAY_URL || 'http://localhost:8080'

function getToken(): string | null {
  if (typeof window !== 'undefined') {
    return localStorage.getItem('access_token')
  }
  return null
}

function authHeaders(): HeadersInit {
  const token = getToken()
  return {
    'Content-Type': 'application/json',
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
  }
}

export async function listProducts(params?: { page?: number; pageSize?: number; categoryId?: string; vendorId?: string; query?: string; active?: boolean }): Promise<ListProductsResponse> {
  const query = new URLSearchParams()
  if (params?.page) query.set('page', params.page.toString())
  if (params?.pageSize) query.set('pageSize', params.pageSize.toString())
  if (params?.categoryId) query.set('categoryId', params.categoryId)
  if (params?.vendorId) query.set('vendorId', params.vendorId)
  if (params?.query) query.set('query', params.query)
  if (params?.active !== undefined) query.set('active', params.active.toString())

  const res = await fetch(`${GATEWAY_URL}/api/v1/products?${query}`, {
    headers: authHeaders(),
  })
  if (!res.ok) throw new Error(`Failed to list products: ${res.statusText}`)
  return res.json()
}

export async function getProduct(id: string): Promise<Product> {
  const res = await fetch(`${GATEWAY_URL}/api/v1/products/${id}`, {
    headers: authHeaders(),
  })
  if (!res.ok) throw new Error(`Failed to get product: ${res.statusText}`)
  return res.json()
}
