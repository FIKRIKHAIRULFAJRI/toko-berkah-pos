import { api } from './api.js'
import { syncBadges } from './notifications.js'

const STORAGE_PREFIX = 'pos:dashboard:'

let cachedUserId = null
let cachedData = null
let prefetchedAt = 0

function storageKey(userId) {
  return `${STORAGE_PREFIX}${userId}`
}

function readStoredDashboard(userId) {
  try {
    const raw = sessionStorage.getItem(storageKey(userId))
    if (!raw) return null
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object' || !parsed.summary) return null
    return parsed
  } catch {
    return null
  }
}

export function getCachedDashboard(userId) {
  if (!userId) return null
  if (cachedUserId === userId && cachedData) return cachedData
  const stored = readStoredDashboard(userId)
  if (!stored) return null
  cachedUserId = userId
  cachedData = stored
  prefetchedAt = 0
  syncBadges(stored)
  return stored
}

export function consumeFreshPrefetch(userId, maxAgeMs = 5000) {
  const fresh = Boolean(userId && cachedUserId === userId && cachedData && prefetchedAt > 0 && (Date.now() - prefetchedAt) < maxAgeMs)
  prefetchedAt = 0
  return fresh
}

export function setCachedDashboard(userId, data) {
  if (!userId || !data) return
  cachedUserId = userId
  cachedData = data
  try {
    sessionStorage.setItem(storageKey(userId), JSON.stringify(data))
  } catch {
    // Ignore storage quota errors; in-memory cache still works.
  }
  syncBadges(data)
}

export function clearDashboardCache() {
  try {
    if (cachedUserId) sessionStorage.removeItem(storageKey(cachedUserId))
    for (let i = sessionStorage.length - 1; i >= 0; i--) {
      const key = sessionStorage.key(i)
      if (key?.startsWith(STORAGE_PREFIX) || key?.startsWith('pos:report-summary:')) sessionStorage.removeItem(key)
    }
  } catch {
    // Ignore storage access errors.
  }
  cachedUserId = null
  cachedData = null
  prefetchedAt = 0
}

export async function prefetchDashboard(userId) {
  if (!userId) return null
  try {
    const data = await api('/dashboard')
    setCachedDashboard(userId, data)
    prefetchedAt = Date.now()
    return data
  } catch {
    return null
  }
}
