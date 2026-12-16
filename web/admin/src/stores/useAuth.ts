import { ref, onMounted, watch } from 'vue'

export const useAuth = () => {
  const token = ref<string | null>(null)
  const user = ref<{ subject: string; role: string } | null>(null)
  const isLoading = ref(true)

  const fetchUser = async () => {
    try {
      const res = await fetch('/api/v1/me', {
        headers: { Authorization: `Bearer ${token.value}` },
      })
      if (res.ok) {
        const data = await res.json()
        user.value = { subject: data.subject, role: data.role }
      }
    } catch (e) {
      console.error(e)
    } finally {
      isLoading.value = false
    }
  }

  onMounted(() => {
    const stored = localStorage.getItem('access_token')
    if (stored) {
      token.value = stored
      fetchUser()
    } else {
      isLoading.value = false
    }
  })

  watch(user, (newUser) => {
    if (newUser) {
      localStorage.setItem('user_role', newUser.role)
    }
  }, { deep: true })

  return { token, user, isLoading, fetchUser }
}
