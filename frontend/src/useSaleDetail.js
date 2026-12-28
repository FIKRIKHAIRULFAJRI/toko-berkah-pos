import { onScopeDispose, ref } from 'vue'
import { errorMessage } from './api.js'
import { useSessionApi } from './session.js'

export function useSaleDetail(id) {
  const { request } = useSessionApi()
  const sale = ref(null)
  const loading = ref(false)
  const error = ref('')
  const missing = ref(false)
  let active

  async function load() {
    active?.abort()
    const controller = new AbortController()
    active = controller
    loading.value = true
    error.value = ''
    missing.value = false
    try {
      const result = await request(`/sales/${encodeURIComponent(id)}`, { signal: controller.signal })
      if (!controller.signal.aborted) sale.value = result
    } catch (err) {
      if (controller.signal.aborted) return
      missing.value = err.status === 404
      error.value = missing.value ? 'Transaksi tidak ditemukan.' : errorMessage(err)
    } finally {
      if (active === controller) loading.value = false
    }
  }

  load()
  onScopeDispose(() => active?.abort())
  return { sale, loading, error, missing, load }
}
