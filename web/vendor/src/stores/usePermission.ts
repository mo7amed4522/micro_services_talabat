import { computed, ref } from 'vue'

export const usePermission = () => {
  const userRole = ref<string>(localStorage.getItem('user_role') || '')

  const can = (action: 'create' | 'read' | 'update' | 'delete', resource: 'product' | 'dashboard' | 'invoice' | 'payment'): boolean => {
    if (!userRole.value) return false
    // Admin has all permissions
    if (userRole.value === 'admin') return true
    // Role-based permissions
    const permissions: Record<string, Record<string, boolean>> = {
      editor: { create: true, read: true, update: false, delete: false },
      viewer: { create: false, read: true, update: false, delete: false },
    }
    return (permissions[userRole.value]?.[action] ?? false)
  }

  const canAny = (): boolean => {
    if (!userRole.value) return false
    return true
  }

  return { can, canAny, userRole }
}
