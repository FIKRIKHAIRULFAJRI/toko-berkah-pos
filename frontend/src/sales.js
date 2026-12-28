import { positiveDecimal, scaledQuantity } from './cash.js'
import { unitName } from './format.js'

export const saleStatuses = { SUCCESS: 'Berhasil', PENDING_CONFIRMATION: 'Menunggu Konfirmasi', CANCELLED: 'Dibatalkan' }
export const saleMethods = { CASH: 'Tunai', TRANSFER: 'Transfer' }

const cleanNumber = (value) => positiveDecimal(value) ?? String(value ?? '')

export function saleEntry(line) {
  const item = { kind: line.kind, product_id: line.product_id }
  if (line.kind === 'REGULAR') {
    item.sale_unit_id = line.sale_unit_id
    item.quantity = cleanNumber(line.quantity)
    item.existing_line_id = line.id
  } else {
    item.unit_label = line.unit_label
    item.unit_price_idr = cleanNumber(line.unit_price_idr)
    if (line.subtotal_idr) item.subtotal_idr = String(line.subtotal_idr)
    if (line.weighed_kg) item.weighed_kg = cleanNumber(line.weighed_kg)
    item.colors = line.stock_lines.map((stock) => ({
      stock_item_id: stock.stock_item_id, weight: cleanNumber(stock.sale_quantity),
      stock_factor: cleanNumber(stock.stock_factor), expected_stock_unit: stock.base_unit,
    }))
  }
  return {
    item, label: unitName(line.unit_label), name: line.product_name,
    stock: line.stock_lines.map((stock) => ({ id: stock.stock_item_id, color: stock.color_name })),
    historical: line.kind === 'REGULAR' ? line : null,
  }
}

export function debitRows(sale) {
  const grouped = new Map()
  for (const line of sale.items) {
    for (const stock of line.stock_lines) {
      const id = stock.stock_item_id
      if (!grouped.has(id)) {
        grouped.set(id, {
          id, name: stock.color_name ? `${line.product_name} · ${stock.color_name}` : line.product_name,
          unit: stock.base_unit, scaled: 0n,
        })
      }
      grouped.get(id).scaled += scaledQuantity(stock.stock_quantity)
    }
  }
  return [...grouped.values()].map((row) => {
    const digits = row.scaled.toString().padStart(7, '0')
    return { ...row, debit: `${digits.slice(0, -6)}.${digits.slice(-6)}` }
  })
}
