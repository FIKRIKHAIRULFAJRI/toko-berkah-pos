import { readonly, shallowRef } from 'vue'
import { useRouter } from 'vue-router'
import { api } from './api.js'
import { clearDashboardCache } from './dashboardState.js'

const currentSession = shallowRef(null)
export const session = readonly(currentSession)

export async function refreshSession() {
  const prevUserId = currentSession.value?.user?.id ?? null
  const next = await api('/auth/session')
  currentSession.value = next
  if (!next?.user || (prevUserId && next.user.id !== prevUserId)) {
    clearDashboardCache()
  }
  return currentSession.value
}

export function clearSession() {
  currentSession.value = { user: null }
  clearDashboardCache()
}

export async function login(username, password) {
  const { csrf_token: csrf } = await refreshSession()
  clearDashboardCache()
  currentSession.value = await api('/auth/login', { method: 'POST', body: { username, password }, csrf })
}

export async function resetPassword(username, recoveryPin, newPassword) {
  const { csrf_token: csrf } = await refreshSession()
  await api('/auth/reset-password', {
    method: 'POST',
    body: { username, recovery_pin: recoveryPin, new_password: newPassword },
    csrf,
  })
}

export async function logout({ clear = true } = {}) {
  await api('/auth/logout', { method: 'POST', csrf: currentSession.value?.csrf_token })
  if (clear) clearSession()
}

export function useSessionApi() {
  const router = useRouter()

  async function toLogin() {
    clearSession()
    await router.replace('/login')
  }

  async function request(path, options = {}) {
    const accountId = session.value?.user?.id
    try {
      return await api(path, { ...options, csrf: options.method ? session.value?.csrf_token : undefined })
    } catch (error) {
      if (error.status === 401 && session.value?.user?.id === accountId) await toLogin()
      if (error.code === 'CSRF_INVALID') {
        const current = await refreshSession()
        if (!current.user) await toLogin()
        else if (current.user.id !== accountId) await router.replace('/dashboard')
      }
      throw error
    }
  }

  return { request, toLogin }
}
