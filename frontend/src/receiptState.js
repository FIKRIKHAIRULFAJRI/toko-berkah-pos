import { shallowRef } from 'vue'

export const receiptRequest = shallowRef(null)
let receiptTrigger = null

export function openReceipt(id, event = null, notice = '') {
  if (id == null) return
  const candidate = event?.currentTarget ?? (event instanceof Element ? event : null)
  receiptTrigger = candidate instanceof HTMLElement
    ? candidate
    : (document.activeElement instanceof HTMLElement ? document.activeElement : null)
  receiptRequest.value = { id: String(id), notice, key: Symbol('receipt') }
}

export function openReceiptFromLink(event, id) {
  if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || event.button !== 0) return
  event.preventDefault()
  openReceipt(id, event)
}

export function closeReceipt({ restoreFocus = true } = {}) {
  if (!receiptRequest.value) return
  receiptRequest.value = null
  const target = receiptTrigger
  receiptTrigger = null
  if (!restoreFocus) return
  requestAnimationFrame(() => {
    if (target?.isConnected && !target.disabled) target.focus()
    else document.getElementById('app-content')?.focus()
  })
}
