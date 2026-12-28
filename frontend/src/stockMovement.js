import { quantity } from './format.js'

export const movementKinds = {
  OPENING: 'Stok awal',
  RECEIPT: 'Barang masuk',
  ADJUSTMENT: 'Penyesuaian stok',
  SALE: 'Terjual',
  SALE_REVERSAL: 'Pembatalan penjualan',
}

export function stockChange(movement) {
  const sign = movement.delta.startsWith('-') ? '' : '+'
  return `${sign}${quantity(movement.delta)} ${movement.base_unit}`
}

function cleanReason(reason, label) {
  const text = String(reason ?? '').trim().replace(/\s+/g, ' ')
  if (!text) return ''
  const lowerText = text.toLowerCase()
  const lowerLabel = label.toLowerCase()
  if (lowerText === lowerLabel) return ''
  if (lowerText.startsWith(lowerLabel)) {
    return text.slice(label.length).replace(/^[\s:·—–-]+/, '').trim()
  }
  return text
}

export function movementNote(movement) {
  const label = movementKinds[movement.kind] ?? movement.kind ?? ''
  const rawReason = String(movement.reason ?? '').trim().replace(/\s+/g, ' ')
  const reason = cleanReason(rawReason, label)
  let note = label
  if (movement.sale_number) note += ` · Transaksi ${movement.sale_number}`
  if (reason) return `${note} · ${reason}`
  if (!rawReason && !movement.sale_number && (movement.kind === 'RECEIPT' || movement.kind === 'ADJUSTMENT')) {
    return `${note} (keterangan tidak dicatat)`
  }
  return note
}
