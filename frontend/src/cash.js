import { decimal } from './format.js'

export function positiveDecimal(value) {
  const text = decimal(value)
  if (!/^\d+(?:\.\d+)?$/.test(text)) return null
  const [whole, fraction = ''] = text.split('.')
  const integer = whole.replace(/^0+(?=\d)/, '')
  const decimals = fraction.replace(/0+$/, '')
  if (integer.length > 12 || decimals.length > 6 || (integer === '0' && !decimals)) return null
  return decimals ? `${integer}.${decimals}` : integer
}

export function scaledQuantity(value) {
  const [whole, fraction = ''] = String(value).split('.')
  return BigInt(`${whole}${fraction.padEnd(6, '0')}`)
}

const DECIMAL_SCALE = 10n ** 6n
const DECIMAL_SCALE_SQUARED = DECIMAL_SCALE * DECIMAL_SCALE

function formatScaledDecimal(scaled) {
  const whole = scaled / DECIMAL_SCALE
  const fraction = (scaled % DECIMAL_SCALE).toString().padStart(6, '0').replace(/0+$/, '')
  return fraction ? `${whole}.${fraction}` : `${whole}`
}

export function sumDecimals(values) {
  return formatScaledDecimal(values.reduce((sum, value) => sum + scaledQuantity(value), 0n))
}

export function multiplyRupiah(quantityValue, priceValue) {
  const product = scaledQuantity(quantityValue) * scaledQuantity(priceValue)
  return ((product + DECIMAL_SCALE_SQUARED / 2n) / DECIMAL_SCALE_SQUARED).toString()
}

export function stockNeeded(weight, factor) {
  const result = (scaledQuantity(weight) * scaledQuantity(factor)).toString().padStart(13, '0')
  return `${result.slice(0, -12)}.${result.slice(-12)}`
}

export function stockShortages(preview) {
  return preview?.stock_requirements.filter(({ required, available }) => scaledQuantity(required) > scaledQuantity(available)) ?? []
}

export function reviewedItems(entries, preview) {
  return entries.map(({ item }, index) => {
    const line = preview.items[index]
    if (item.kind === 'REGULAR') {
      const [stock] = line.stock_lines
      return {
        ...item,
        expected_unit_price_idr: line.unit_price_idr,
        expected_stock_factor: stock.stock_factor,
        expected_stock_unit: stock.base_unit,
      }
    }
    return {
      ...item,
      colors: item.colors.map((color) => ({
        ...color,
        expected_stock_unit: line.stock_lines.find((stock) => stock.stock_item_id === color.stock_item_id).base_unit,
      })),
    }
  })
}
