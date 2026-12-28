import { computed, onScopeDispose, ref } from 'vue'
import { useRouter } from 'vue-router'
import { reviewedItems, stockShortages } from './cash.js'
import { rupiah } from './format.js'
import { notify, refreshBadges } from './notifications.js'
import { saleEntry } from './sales.js'
import { session, useSessionApi } from './session.js'
import { operationError, stateConflict, useSaleOperation } from './useSaleOperation.js'

const priceConflicts = ['PRICE_CHANGED', 'STOCK_FACTOR_CHANGED', 'STOCK_UNIT_CHANGED', 'TOTAL_CHANGED']

export function cartError(error) {
  if (error.status === 404) return 'Produk, satuan jual, atau warna tidak lagi tersedia. Periksa kembali keranjang.'
  return operationError(error)
}

export function useSaleCart(correction) {
  const router = useRouter()
  const { request } = useSessionApi()
  const saleId = correction?.id
  const storageKey = `pos:cash:${session.value.user.id}`
  const revision = correction ? { sale_id: saleId, revision: correction.revision } : {}

  function readStorage() {
    try {
      return JSON.parse(sessionStorage.getItem(storageKey))
    } catch {
      return null
    }
  }

  const withKey = (entry) => (entry?._key ? entry : { ...entry, _key: crypto.randomUUID() })
  const stored = correction ? null : readStorage()
  const entries = ref((correction ? correction.items.map(saleEntry) : (Array.isArray(stored?.entries) ? stored.entries : [])).map(withKey))
  const preview = ref(null)
  const method = ref(null)
  const error = ref('')
  const conflict = ref(null)
  const reportedShortages = ref([])
  const previewing = ref(false)
  const shortages = computed(() => reportedShortages.value.length ? reportedShortages.value : stockShortages(preview.value))
  const canReview = computed(() => !!preview.value && preview.value.total_idr !== '0' && !conflict.value)
  const payable = computed(() => canReview.value && !shortages.value.length)
  let active

  function persist(pending = null) {
    sessionStorage.setItem(storageKey, JSON.stringify({ entries: entries.value, pending }))
  }

  function returnToQueue(message, tone = 'info') {
    if (message) notify(message, tone)
    return router.replace('/transaksi/transfer')
  }

  const action = useSaleOperation({
    saleId,
    storage: correction ? undefined : {
      read: () => readStorage()?.pending,
      write: persist,
      clear: (succeeded) => succeeded ? sessionStorage.removeItem(storageKey) : persist(),
    },
    async onSuccess(result) {
      entries.value = []
      preview.value = null
      method.value = null
      if (correction) {
        refreshBadges()
        await returnToQueue(`Koreksi ${correction.sale_number} tersimpan. Cocokkan kembali dana sebelum konfirmasi.`, 'success')
      } else if (result.method === 'CASH') {
        refreshBadges()
        notify(`Pembayaran tunai ${result.sale_number} berhasil. Total ${rupiah(result.total_idr)}.`, 'success')
      } else {
        refreshBadges()
        notify(`Transfer ${result.sale_number} tersimpan. Menunggu konfirmasi dana masuk.`, 'info')
      }
    },
    async onError(err, body) {
      if (correction && stateConflict(err)) {
        return returnToQueue('Revisi atau status transaksi berubah. Antrean dimuat ulang.', 'info')
      }
      method.value = null
      preview.value = null
      error.value = cartError(err)
      if (priceConflicts.includes(err.code)) {
        conflict.value = { code: err.code, context: err.context, items: body.items, total: body.expected_total_idr }
      }
      reportedShortages.value = err.context?.shortages ?? []
    },
  })

  async function refreshPreview() {
    if (action.pending.value || !entries.value.length) return
    active?.abort()
    const controller = new AbortController()
    active = controller
    preview.value = null
    error.value = ''
    previewing.value = true
    try {
      const data = await request('/sales/preview', {
        method: 'POST', body: { ...revision, items: entries.value.map(({ item }) => item) }, signal: controller.signal,
      })
      if (controller.signal.aborted) return
      reportedShortages.value = []
      preview.value = data
    } catch (err) {
      if (controller.signal.aborted) return
      if (correction && stateConflict(err)) {
        return returnToQueue('Revisi atau status transaksi berubah. Antrean dimuat ulang.', 'info')
      }
      if (err.code === 'STOCK_UNIT_CHANGED') {
        conflict.value = { context: err.context, code: err.code, items: entries.value.map(({ item }) => item) }
      }
      error.value = cartError(err)
    } finally {
      if (active === controller) previewing.value = false
    }
  }

  function changeEntries(next) {
    if (action.pending.value || action.saving.value) return
    active?.abort()
    previewing.value = false
    preview.value = null
    conflict.value = null
    error.value = ''
    reportedShortages.value = []
    entries.value = next
    if (!correction) {
      try {
        persist()
      } catch {
        // The draft remains editable; saving still requires a recovery marker.
      }
    }
    if (next.length) refreshPreview()
  }

  function reviewChanges() {
    if (!preview.value || previewing.value || action.pending.value) return
    conflict.value = null
  }

  function save() {
    if (!canReview.value || action.pending.value || action.saving.value) return
    const body = { expected_total_idr: preview.value.total_idr, items: reviewedItems(entries.value, preview.value) }
    if (correction) return action.submit('SALE_UPDATE_ITEMS', { ...body, revision: correction.revision })
    if (!payable.value || !['CASH', 'TRANSFER'].includes(method.value)) return
    return action.submit('SALE_CREATE', { method: method.value, ...body })
  }

  if (!action.pending.value && entries.value.length) refreshPreview()
  onScopeDispose(() => active?.abort())

  return {
    ...action, entries, preview, method, error, conflict, shortages,
    canReview, payable, previewing, refreshPreview, changeEntries, reviewChanges, save,
  }
}
