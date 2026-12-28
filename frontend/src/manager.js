import { computed, nextTick, onScopeDispose, ref } from 'vue'
import { errorMessage } from './api.js'
export { useSessionApi as useManagerApi } from './session.js'
export { decimal, quantity } from './format.js'

export function managerError(error) {
  if (error.code === 'CSRF_INVALID') return 'Sesi diperbarui. Ulangi tindakan bila masih diperlukan.'
  if (error.code === 'LAST_ACTIVE_MANAGER') return 'Minimal satu akun Pengelola harus tetap aktif.'
  if (error.code === 'STOCK_UNIT_LOCKED') return 'Satuan stok terkunci karena telah dipakai pada transaksi atau mutasi.'
  return errorMessage(error)
}

export function useFormFeedback() {
  const error = ref('')
  const fields = ref({})

  function clear() {
    error.value = ''
    fields.value = {}
  }

  async function fail(message, form, issues = []) {
    error.value = message
    const inputs = Array.from(form?.elements ?? [])
    fields.value = Object.fromEntries(issues.flatMap(({ field }) => {
      const name = field.slice(1)
      return inputs.some((input) => input.name === name) ? [[name, 'Periksa nilai pada kolom ini.']] : []
    }))
    await nextTick()
    inputs.find((input) => fields.value[input.name] && !input.disabled)?.focus()
  }

  return { error, fields, clear, fail }
}

export function usePages(request, path, mapRows = (rows) => rows, options = {}) {
  const rows = ref([])
  const loading = ref(false)
  const error = ref('')
  const total = ref(0)
  const page = ref(1)
  const pageSize = ref(options.pageSize ?? 10)
  const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize.value)))
  let filters = {}
  let active

  async function load({ clear = false } = {}) {
    active?.abort()
    const controller = new AbortController()
    active = controller
    if (clear) {
      rows.value = []
      total.value = 0
    }
    const previousTotal = total.value
    const params = new URLSearchParams(Object.entries(filters).filter(([, value]) => value !== '' && value != null))
    params.set('limit', String(pageSize.value))
    params.set('page', String(page.value))
    loading.value = true
    error.value = ''
    try {
      const response = await request(`${path}?${params}`, { signal: controller.signal, page: true })
      const items = await mapRows(response.data, { signal: controller.signal })
      if (controller.signal.aborted) return
      const meta = response.pagination ?? {}
      const nextTotal = Number(meta.total ?? 0)
      if (!items.length && page.value > 1 && nextTotal === 0) {
        const fallback = Math.max(1, Math.min(page.value - 1, Math.ceil(previousTotal / pageSize.value) || 1))
        page.value = fallback
        return load()
      }
      rows.value = items
      total.value = nextTotal
    } catch (err) {
      if (controller.signal.aborted) return
      error.value = managerError(err)
    } finally {
      if (active === controller) loading.value = false
    }
  }

  function apply(next = {}) {
    filters = { ...next }
    page.value = 1
    return load({ clear: !options.keepRows })
  }
  function goTo(next) {
    const target = Math.min(Math.max(1, Number(next) || 1), totalPages.value)
    if (target === page.value) return
    page.value = target
    return load()
  }
  onScopeDispose(() => active?.abort())
  return {
    rows, loading, error, total, page, pageSize, totalPages,
    apply, goTo,
    reload: () => load(),
    retry: () => load(),
  }
}

export function useRows(request, path, mapRows = (rows) => rows, options = {}) {
  const rows = ref([])
  const loading = ref(false)
  const error = ref('')
  let filters = {}
  let active

  async function load() {
    active?.abort()
    const controller = new AbortController()
    active = controller
    loading.value = true
    error.value = ''
    try {
      const collected = []
      let page = 1
      for (;;) {
        const params = new URLSearchParams(Object.entries(filters).filter(([, value]) => value !== '' && value != null))
        params.set('limit', '100')
        params.set('page', String(page))
        const response = await request(`${path}?${params}`, { signal: controller.signal, page: true })
        const items = await mapRows(response.data, { signal: controller.signal })
        if (controller.signal.aborted) return
        collected.push(...items)
        const total = Number(response.pagination?.total ?? collected.length)
        if (!items.length || collected.length >= total) break
        page += 1
      }
      rows.value = collected
    } catch (err) {
      if (controller.signal.aborted) return
      error.value = managerError(err)
    } finally {
      if (active === controller) loading.value = false
    }
  }

  function apply(next = {}) {
    filters = { ...next }
    if (!options.keepRows) rows.value = []
    return load()
  }

  onScopeDispose(() => active?.abort())
  return {
    rows, loading, error,
    apply,
    reload: () => load(),
    retry: () => load(),
  }
}

export function productPricingLabel(item) {
  if (item?.pricing_mode === 'MANUAL') return 'Harga eceran'
  if (item?.pricing_mode === 'WEIGHED' || (!item?.pricing_mode && item?.kind === 'THREAD')) return 'Ditimbang'
  return 'Harga tetap'
}
export const roles = { CASHIER: 'Kasir', MANAGER: 'Pengelola' }
export const activeLabel = (active) => active ? 'Aktif' : 'Nonaktif'
