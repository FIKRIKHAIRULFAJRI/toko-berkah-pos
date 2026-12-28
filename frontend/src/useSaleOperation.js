import { onMounted, onScopeDispose, ref } from 'vue'
import { errorMessage } from './api.js'
import { session, useSessionApi } from './session.js'

const operations = {
  SALE_CREATE: { roles: ['CASHIER'], method: 'POST' },
  SALE_UPDATE_ITEMS: { roles: ['CASHIER'], method: 'PUT', suffix: '/items' },
  SALE_CONFIRM_TRANSFER: { roles: ['CASHIER', 'MANAGER'], method: 'POST', suffix: '/confirm-transfer' },
  SALE_CANCEL_PENDING_TRANSFER: { roles: ['CASHIER', 'MANAGER'], method: 'POST', suffix: '/cancel-pending-transfer' },
}

export const stateConflict = (error) => ['REVISION_CONFLICT', 'INVALID_STATUS_TRANSITION'].includes(error.code)

export function operationError(error) {
  if (error.code === 'CSRF_INVALID') return 'Sesi diperbarui. Ulangi tindakan bila masih diperlukan.'
  if (error.code === 'RECOVERY_STORAGE_UNAVAILABLE') return 'Pemulihan transaksi tidak dapat disimpan di tab ini. Permintaan belum dikirim.'
  return errorMessage(error)
}

export function useSaleOperation({ saleId, storage, onSuccess, onError }) {
  const { request } = useSessionApi()
  const actor = session.value.user
  const key = `pos:sale-operation:${actor.id}:${saleId}`
  const read = storage?.read ?? (() => JSON.parse(sessionStorage.getItem(key)))
  const write = storage?.write ?? ((marker) => sessionStorage.setItem(key, JSON.stringify(marker)))
  const clear = storage?.clear ?? (() => sessionStorage.removeItem(key))
  const pending = ref(readMarker())
  const recovering = ref(!!pending.value)
  const saving = ref(false)
  const checking = ref(false)
  const retryReady = ref(false)
  const notFound = ref(false)
  const recoveryMessage = ref('')
  // Only checkout bodies are persisted. Actions on existing sales can contain bank details.
  let original = pending.value?.operation === 'SALE_CREATE' ? pending.value.body : null
  let resultRequest
  let disposed = false

  function allowed(operation) {
    return operations[operation]?.roles.includes(actor.role) && (operation === 'SALE_CREATE') === !saleId
  }

  function readMarker() {
    try {
      const marker = read()
      return marker?.accountId === actor.id && marker.saleId === saleId && allowed(marker.operation) ? marker : null
    } catch {
      return null
    }
  }

  function clearMarker(attempt, succeeded) {
    if (readMarker()?.requestKey === attempt.requestKey) {
      try {
        clear(succeeded)
      } catch {
        // A marker that could not be cleared can still be checked on reload.
      }
    }
    pending.value = null
    recovering.value = false
    original = null
  }

  function isCurrentActor() {
    return !disposed && session.value?.user?.id === actor.id && session.value.user.role === actor.role
  }

  async function finish(attempt, result) {
    if (!isCurrentActor()) return
    clearMarker(attempt, true)
    await onSuccess(result, attempt.operation)
  }

  async function checkResult() {
    if (!isCurrentActor() || !pending.value || saving.value || checking.value) return
    const attempt = pending.value
    const controller = new AbortController()
    resultRequest = controller
    checking.value = true
    recoveryMessage.value = ''
    retryReady.value = false
    notFound.value = false
    let result
    try {
      const data = await request(`/sales/operation-results/${attempt.requestKey}?operation=${attempt.operation}`, {
        signal: AbortSignal.any([controller.signal, AbortSignal.timeout(15000)]),
      })
      if (!controller.signal.aborted) result = data.result
    } catch (error) {
      if (controller.signal.aborted) return
      if (error.code === 'OPERATION_RESULT_NOT_FOUND') {
        retryReady.value = !!original
        notFound.value = !original
        recoveryMessage.value = original
          ? 'Hasil belum dapat dipastikan. Periksa lagi atau ulangi permintaan asli.'
          : 'Hasil belum dapat dipastikan. Permintaan asli sudah tidak tersedia. Periksa detail atau Riwayat, lalu cek hasil lagi.'
      } else recoveryMessage.value = operationError(error)
    } finally {
      checking.value = false
    }
    if (result) await finish(attempt, result)
  }

  async function send(attempt, retrying) {
    saving.value = true
    retryReady.value = false
    recoveryMessage.value = ''
    const { method, suffix } = operations[attempt.operation]
    const path = saleId ? `/sales/${saleId}${suffix}` : '/sales'
    const body = original
    let result
    try {
      result = await request(path, { method, body, requestKey: attempt.requestKey, signal: AbortSignal.timeout(15000) })
    } catch (error) {
      const unknown = !error.status || error.status >= 500 || error.status === 408
      if (unknown || error.code === 'IDEMPOTENCY_CONFLICT' || (retrying && [400, 401, 403, 429].includes(error.status))) {
        recovering.value = true
        recoveryMessage.value = unknown
          ? 'Jawaban penyimpanan tidak diterima. Periksa hasil transaksi sebelum mencoba lagi.'
          : operationError(error)
      } else {
        clearMarker(attempt, false)
        if (isCurrentActor()) await onError(error, body)
      }
    } finally {
      // Keep action buttons locked until the new detail has loaded.
      try {
        if (result) await finish(attempt, result)
      } finally {
        saving.value = false
      }
    }
  }

  function submit(operation, body) {
    if (!isCurrentActor() || !allowed(operation) || pending.value || saving.value || readMarker()) return
    const marker = { accountId: actor.id, saleId, operation, requestKey: crypto.randomUUID() }
    if (operation === 'SALE_CREATE') marker.body = body
    try {
      write(marker)
    } catch {
      onError({ code: 'RECOVERY_STORAGE_UNAVAILABLE' }, body)
      return
    }
    pending.value = marker
    recovering.value = false
    original = body
    return send(marker, false)
  }

  function retry() {
    if (isCurrentActor() && pending.value && original && retryReady.value && !saving.value && !checking.value) {
      return send(pending.value, true)
    }
  }

  function dismiss() {
    if (!isCurrentActor() || !pending.value || saving.value || checking.value) return
    clearMarker(pending.value, false)
    recoveryMessage.value = ''
    retryReady.value = false
    notFound.value = false
  }

  onMounted(() => { if (pending.value) checkResult() })
  onScopeDispose(() => {
    disposed = true
    resultRequest?.abort()
    original = null
  })

  return { pending, recovering, saving, checking, retryReady, notFound, recoveryMessage, checkResult, submit, retry, dismiss }
}
