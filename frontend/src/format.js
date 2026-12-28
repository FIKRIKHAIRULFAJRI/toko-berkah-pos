const number = new Intl.NumberFormat('id-ID')

export const decimal = (value) => String(value).trim().replace(',', '.')

export function quantity(value) {
  const [whole, fractional] = String(value).split('.')
  const fraction = fractional?.replace(/0+$/, '')
  const formatted = number.format(BigInt(whole))
  return `${whole === '-0' ? '-' : ''}${formatted}${fraction ? `,${fraction}` : ''}`
}

export const rupiah = (value) => `Rp${quantity(value)}`

export function unitName(label) {
  return typeof label === 'string' && label.trim().toLowerCase() === 'persatuan' ? 'Produk' : label
}
