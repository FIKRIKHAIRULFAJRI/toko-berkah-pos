import { reactive, ref } from 'vue'
import { api } from './api.js'
import { session } from './session.js'

let nextToastId = 1
const timers = new Map()
let pollTimer = null
let activeRefresh = null

export const toasts = ref([])
export const badges = reactive({
  pendingTransfers: 0,
  outOfStock: 0,
})

function stopTimer(id) {
  const timer = timers.get(id)
  if (timer?.handle) clearTimeout(timer.handle)
  timers.delete(id)
}

function armTimer(id, remaining) {
  const handle = setTimeout(() => dismissToast(id), remaining)
  timers.set(id, { handle, remaining, startedAt: Date.now() })
}

export function dismissToast(id) {
  stopTimer(id)
  toasts.value = toasts.value.filter((item) => item.id !== id)
}

export function pauseToast(id) {
  const timer = timers.get(id)
  if (!timer?.handle) return
  clearTimeout(timer.handle)
  timer.remaining = Math.max(0, timer.remaining - (Date.now() - timer.startedAt))
  timer.handle = null
}

export function resumeToast(id) {
  const timer = timers.get(id)
  if (!timer || timer.handle) return
  armTimer(id, timer.remaining)
}

export function notify(message, tone = 'success', options = {}) {
  if (!message) return
  const { duration = 3500, detail = '' } = typeof options === 'number' ? { duration: options } : (options ?? {})
  const id = nextToastId++
  const next = [...toasts.value, { id, tone, message, detail }]
  for (const dropped of next.slice(0, -3)) stopTimer(dropped.id)
  toasts.value = next.slice(-3)
  if (duration > 0) armTimer(id, duration)
}

export function syncBadges(dashboard) {
  if (!dashboard) return
  badges.pendingTransfers = Number(dashboard.pending_transfers?.count ?? 0)
  badges.outOfStock = Number(dashboard.out_of_stock?.count ?? 0)
}

export async function refreshBadges() {
  if (!session.value?.user) {
    badges.pendingTransfers = 0
    badges.outOfStock = 0
    return
  }
  activeRefresh?.abort()
  const controller = new AbortController()
  activeRefresh = controller
  try {
    const data = await api('/dashboard', { signal: controller.signal })
    if (!controller.signal.aborted) syncBadges(data)
  } catch {
    // Keep last known badge counts on transient network errors.
  }
}

function onVisibilityChange() {
  if (document.visibilityState === 'visible' && session.value?.user) {
    refreshBadges()
  }
}

export function startBadgePolling({ immediate = true } = {}) {
  if (pollTimer) return
  if (immediate) refreshBadges()
  pollTimer = setInterval(() => {
    if (document.visibilityState === 'visible' && session.value?.user) {
      refreshBadges()
    }
  }, 30000)
  document.addEventListener('visibilitychange', onVisibilityChange)
}

export function stopBadgePolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
  activeRefresh?.abort()
  badges.pendingTransfers = 0
  badges.outOfStock = 0
  document.removeEventListener('visibilitychange', onVisibilityChange)
}
