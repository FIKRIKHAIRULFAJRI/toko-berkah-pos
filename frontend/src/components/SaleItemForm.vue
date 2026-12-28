<script setup>
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { Plus, Trash2 } from '@lucide/vue'
import { multiplyRupiah, positiveDecimal, stockNeeded } from '../cash.js'
import { quantity, rupiah, unitName } from '../format.js'

const props = defineProps({
  product: { type: Object, required: true },
  entry: { type: Object, default: null },
})
const emit = defineEmits(['save', 'cancel'])
const product = props.product
const initial = props.entry?.item
const dialog = ref(null)
const form = ref(null)
const error = ref('')
const thread = product.kind === 'THREAD'
const pricingMode = product.pricing_mode || (thread ? 'WEIGHED' : 'FIXED')
const weighed = pricingMode === 'WEIGHED'
const hasColors = weighed || (thread && product.stock_items.some((stock) => stock.color_name))
const stockById = new Map(product.stock_items.map((stock) => [stock.id, stock]))
const singleStock = product.stock_items.length === 1 ? product.stock_items[0] : null
const threadUnit = singleStock?.base_unit ?? product.stock_items[0]?.base_unit ?? 'pcs'

function positiveRupiah(value, maxDigits = 15) {
  const cleaned = String(value ?? '').trim().replaceAll('.', '').replace(/,0+$/, '')
  if (!/^[0-9]+$/.test(cleaned) || cleaned.length > maxDigits || /^0+$/.test(cleaned)) return ''
  return cleaned.replace(/^0+/, '')
}

let nextRow = 1
function colorRow(color) {
  return {
    key: nextRow++,
    stockId: color?.stock_item_id ?? singleStock?.id ?? '',
    qty: color?.weight ?? '',
  }
}

const baseUnit = product.sale_units.find((unit) => positiveDecimal(unit.stock_factor) === '1')
const draft = reactive({
  unit: initial?.sale_unit_id ?? baseUnit?.id ?? (product.sale_units.length === 1 ? product.sale_units[0].id : ''),
  count: initial?.quantity ?? '',
  pricePerKg: initial?.unit_price_idr ?? '',
  weighedKg: initial?.weighed_kg ?? '',
  sellingPrice: initial?.subtotal_idr ?? '',
  singleQty: !hasColors ? (initial?.colors?.[0]?.weight ?? '') : '',
  colors: initial?.colors?.map(colorRow) ?? [colorRow()],
})

const historical = props.entry?.historical
const historicalStock = historical?.stock_lines[0]
const saleUnits = historical
  ? [{ id: historical.sale_unit_id, label: historical.unit_label, price_idr: historical.unit_price_idr, stock_factor: historicalStock.stock_factor },
    ...product.sale_units.filter((unit) => unit.id !== historical.sale_unit_id)]
  : product.sale_units
const selectedUnit = computed(() => saleUnits.find((unit) => unit.id === draft.unit))
const keepsHistory = computed(() => !!historical && draft.unit === historical.sale_unit_id)
const regularStock = computed(() => keepsHistory.value
  ? { ...product.stock_items[0], id: historicalStock.stock_item_id, color_name: historicalStock.color_name, base_unit: historicalStock.base_unit }
  : product.stock_items[0])
const regularQuantity = computed(() => positiveDecimal(draft.count))
const regularStockQuantity = computed(() => selectedUnit.value && regularStock.value && regularQuantity.value
  ? stockNeeded(regularQuantity.value, selectedUnit.value.stock_factor)
  : '')
const regularSubtotal = computed(() => selectedUnit.value && regularQuantity.value
  ? multiplyRupiah(regularQuantity.value, selectedUnit.value.price_idr)
  : '')
const hasConversion = computed(() => !!selectedUnit.value && !!regularStock.value
  && positiveDecimal(selectedUnit.value.stock_factor) !== '1')
const regularHint = computed(() => {
  if (!regularQuantity.value || !selectedUnit.value || !regularSubtotal.value) return ''
  const head = hasConversion.value
    ? `${quantity(regularQuantity.value)} ${unitName(selectedUnit.value.label)} = ${quantity(regularStockQuantity.value)} ${regularStock.value.base_unit}`
    : `${quantity(regularQuantity.value)} ${unitName(selectedUnit.value.label)}`
  return `${head} · ${rupiah(regularSubtotal.value)}`
})
const availableColors = (row) => product.stock_items.filter((stock) =>
  stock.id === row.stockId || !draft.colors.some((other) => other.stockId === stock.id),
)

async function addColor() {
  const row = colorRow()
  draft.colors.push(row)
  await nextTick()
  dialog.value?.querySelector(`[name="color-${row.key}"]`)?.focus()
}

function invalid(message, name) {
  error.value = message
  form.value.elements.namedItem(name)?.focus()
}

function submit() {
  error.value = ''
  const item = { kind: product.kind, product_id: product.id }
  if (thread) {
    const subtotalIdr = positiveRupiah(draft.sellingPrice, weighed ? 15 : 12)
    if (!subtotalIdr) {
      return invalid(
        weighed ? 'Masukkan harga jual dalam Rupiah bulat lebih dari 0.' : 'Masukkan harga jual dalam Rupiah bulat lebih dari 0 (maksimal 12 digit).',
        'subtotal_idr',
      )
    }
    if (weighed) {
      const pricePerKg = positiveDecimal(draft.pricePerKg)
      if (!pricePerKg) return invalid('Masukkan harga per kg yang valid.', 'unit_price_idr')
      const weighedKg = positiveDecimal(draft.weighedKg)
      if (!weighedKg) return invalid('Masukkan hasil timbang (kg) lebih dari 0.', 'weighed_kg')
      item.unit_price_idr = pricePerKg
      item.weighed_kg = weighedKg
    } else {
      item.unit_price_idr = subtotalIdr
    }
    item.subtotal_idr = subtotalIdr
    item.unit_label = threadUnit
    item.colors = []
    if (hasColors) {
      for (const row of draft.colors) {
        const stock = stockById.get(row.stockId)
        if (!stock || item.colors.some((color) => color.stock_item_id === stock.id)) {
          return invalid('Pilih warna aktif yang belum dipakai dalam item ini.', `color-${row.key}`)
        }
        const qty = positiveDecimal(row.qty)
        if (!qty) return invalid('Masukkan jumlah yang valid lebih dari 0.', `qty-${row.key}`)
        item.colors.push({ stock_item_id: stock.id, weight: qty, stock_factor: '1', expected_stock_unit: stock.base_unit })
      }
    } else {
      const stock = product.stock_items[0]
      if (!stock) return invalid('Stok produk tidak tersedia.', 'single_qty')
      const qty = positiveDecimal(draft.singleQty)
      if (!qty) return invalid('Masukkan jumlah yang valid lebih dari 0.', 'single_qty')
      item.unit_label = stock.base_unit
      item.colors.push({ stock_item_id: stock.id, weight: qty, stock_factor: '1', expected_stock_unit: stock.base_unit })
    }
  } else {
    if (!selectedUnit.value || !regularStock.value) return invalid('Pilih satuan jual yang masih aktif.', 'sale_unit_id')
    item.sale_unit_id = draft.unit
    item.quantity = positiveDecimal(draft.count)
    if (!item.quantity) return invalid('Masukkan jumlah yang valid, maksimal 12 digit bulat dan 6 desimal.', 'quantity')
    if (keepsHistory.value) item.existing_line_id = historical.id
  }
  const selectedStock = thread ? item.colors.map((color) => stockById.get(color.stock_item_id)) : [regularStock.value]
  dialog.value?.close()
  emit('save', {
    item,
    label: thread ? item.unit_label : unitName(selectedUnit.value.label),
    name: product.name,
    stock: selectedStock.map(({ id, color_name: color }) => ({ id, color })),
    ...(keepsHistory.value ? { historical } : {}),
  })
}

function cancel() {
  dialog.value?.close()
  emit('cancel')
}

onMounted(() => {
  dialog.value?.showModal()
  form.value?.querySelector('input:not([disabled]), select:not([disabled])')?.focus()
})
</script>

<template>
  <dialog ref="dialog" class="panel sale-item-dialog m-auto max-h-[90dvh] w-[min(32rem,calc(100%_-_2rem))] max-w-none
    overflow-hidden rounded-2xl border border-border-subtle bg-surface p-0 font-[inherit] text-ink shadow-card wrap-anywhere
    open:flex open:flex-col" aria-labelledby="sale-item-title" @cancel.prevent="cancel">
    <form ref="form" autocomplete="off" class="sale-item-form flex min-h-0 flex-1 flex-col" @submit.prevent="submit">
      <header class="flex-none border-b border-border-subtle px-5 py-4 sm:px-6">
        <h2 class="m-0 text-[1.1rem] font-semibold text-ink" id="sale-item-title">{{ entry ? 'Ubah' : 'Tambah' }} {{ product.name }}</h2>
      </header>

      <div class="grid min-h-0 flex-1 content-start gap-4 overflow-y-auto overscroll-contain px-5 py-4 sm:px-6 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden">
        <!-- 1. Produk Harga Tetap (REGULAR) -->
        <template v-if="!thread">
          <p v-if="!regularStock || !product.sale_units.length" class="m-0 rounded-xl border border-action-red/20 bg-status-cancelled-bg px-3.5 py-2.5 text-[.85rem] text-action-red">Satuan jual atau identitas stok tidak tersedia.</p>
          <div v-if="regularStock?.quantity != null" class="flex items-center justify-between gap-2 rounded-xl border border-border-subtle bg-canvas-subtle px-3.5 py-2.5 text-[.85rem]">
            <span class="text-ink-muted">Stok tersedia</span>
            <strong class="font-semibold text-ink tabular-nums">{{ quantity(regularStock.quantity) }} {{ regularStock.base_unit }}</strong>
          </div>
          <div class="sale-field grid gap-1.5 min-w-0 max-w-full">
            <label class="text-[.85rem] font-semibold text-ink" for="cash-sale-unit">Satuan jual</label>
            <select class="min-h-11 w-full min-w-0 rounded-lg border border-control-border bg-white px-3 py-2.5 text-inherit" id="cash-sale-unit" v-model="draft.unit" name="sale_unit_id" required>
              <option value="">Pilih satuan aktif</option>
              <option v-for="unit in saleUnits" :key="unit.id" :value="unit.id">{{ unit.label }} · {{ rupiah(unit.price_idr) }}</option>
            </select>
          </div>
          <p class="m-0 text-[.83rem] text-ink-muted" v-if="hasConversion">1 {{ unitName(selectedUnit.label) }} = {{ quantity(selectedUnit.stock_factor) }} {{ regularStock.base_unit }}</p>
          <small class="block text-ink-muted" v-if="keepsHistory">Harga dan faktor mengikuti transaksi awal untuk satuan ini.</small>
          <div class="grid gap-1.5 min-w-0 max-w-full">
            <label class="text-[.85rem] font-semibold text-ink" for="cash-regular-qty">Jumlah{{ selectedUnit ? ` (${unitName(selectedUnit.label)})` : '' }}</label>
            <input class="min-h-11 w-full min-w-0 rounded-lg border border-control-border bg-white px-3 py-2.5 text-inherit tabular-nums" id="cash-regular-qty" v-model="draft.count" name="quantity" inputmode="decimal" placeholder="Masukkan jumlah" required :aria-describedby="regularHint ? 'regular-quantity-hint' : undefined">
          </div>
          <p class="m-0 rounded-xl border border-border-subtle bg-canvas-subtle px-3.5 py-2.5 text-[.86rem] font-medium text-ink tabular-nums" v-if="regularHint" id="regular-quantity-hint">{{ regularHint }}</p>
        </template>

        <!-- 2. Produk Harga Manual & Benang Kiloan (THREAD) -->
        <template v-else>
          <!-- Pilihan warna + jumlah (pcs) -->
          <div v-if="hasColors" class="grid gap-3">
            <div v-for="(row, index) in draft.colors" :key="row.key"
              class="color-row m-0 grid w-full min-w-0 gap-3 rounded-xl border border-border-subtle bg-canvas-subtle p-3.5">
              <div class="flex items-center justify-between gap-2">
                <span class="text-[.84rem] font-semibold text-ink">Warna {{ index + 1 }}</span>
                <div class="flex items-center gap-2">
                  <span v-if="stockById.has(row.stockId)" class="inline-flex items-center rounded-md border border-border-subtle bg-surface px-2 py-0.5 text-[.76rem] font-medium text-ink-muted tabular-nums">
                    Stok: {{ quantity(stockById.get(row.stockId).quantity) }} {{ stockById.get(row.stockId).base_unit }}
                  </span>
                  <button v-if="draft.colors.length > 1" type="button"
                    class="inline-grid size-8 flex-none cursor-pointer place-items-center rounded-lg border border-action-red/25 bg-action-red-soft text-action-red transition-colors duration-150 hover:not-disabled:bg-action-red hover:not-disabled:text-white disabled:cursor-not-allowed disabled:opacity-50 motion-reduce:transition-none"
                    :aria-label="`Hapus warna ${index + 1}`" title="Hapus warna" @click="draft.colors.splice(index, 1)">
                    <Trash2 :size="15" aria-hidden="true" />
                  </button>
                </div>
              </div>

              <div class="grid grid-cols-2 gap-3 max-[480px]:grid-cols-1">
                <div v-if="singleStock && row.stockId === singleStock.id" class="grid min-w-0 gap-1.5">
                  <span class="text-[.82rem] font-medium text-ink-muted">Warna</span>
                  <div class="flex min-h-11 items-center rounded-lg border border-border-subtle bg-surface px-3 text-[.9rem] font-medium text-ink">{{ singleStock.color_name }}</div>
                </div>
                <div v-else class="grid min-w-0 gap-1.5">
                  <label class="text-[.82rem] font-medium text-ink" :for="`cash-color-${row.key}`">Warna</label>
                  <select class="min-h-11 w-full min-w-0 rounded-lg border border-control-border bg-white px-3 py-2 text-inherit" :id="`cash-color-${row.key}`" v-model="row.stockId" :name="`color-${row.key}`" required>
                    <option value="">Pilih warna</option>
                    <option v-if="row.stockId && !stockById.has(row.stockId)" :value="row.stockId" disabled>Warna lama tidak tersedia</option>
                    <option v-for="stock in availableColors(row)" :key="stock.id" :value="stock.id">{{ stock.color_name }}</option>
                  </select>
                </div>

                <div class="grid min-w-0 gap-1.5">
                  <label class="text-[.82rem] font-medium text-ink" :for="`cash-qty-${row.key}`">Jumlah ({{ stockById.get(row.stockId)?.base_unit || threadUnit }})</label>
                  <input class="min-h-11 w-full min-w-0 rounded-lg border border-control-border bg-white px-3 py-2 text-inherit tabular-nums" :id="`cash-qty-${row.key}`" v-model="row.qty" :name="`qty-${row.key}`" inputmode="decimal" placeholder="Contoh: 1" required>
                </div>
              </div>
            </div>

            <button v-if="product.stock_items.length > 1" type="button"
              class="inline-flex min-h-11 w-full cursor-pointer items-center justify-center gap-1.5 rounded-lg border border-dashed border-accent/45 bg-surface px-4 py-2 text-[.85rem] font-semibold text-accent transition-colors duration-150 hover:not-disabled:border-accent hover:not-disabled:bg-surface-selected disabled:cursor-not-allowed disabled:opacity-55 motion-reduce:transition-none"
              :disabled="draft.colors.length >= product.stock_items.length" @click="addColor">
              <Plus :size="16" :stroke-width="2.2" aria-hidden="true" />Tambah warna
            </button>
          </div>

          <!-- Tanpa warna (Harga manual eceran: jarum, busa, dll.) -->
          <template v-else>
            <div v-if="product.stock_items[0]" class="flex items-center justify-between gap-2 rounded-xl border border-border-subtle bg-canvas-subtle px-3.5 py-2.5 text-[.85rem]">
              <span class="text-ink-muted">Stok tersedia</span>
              <strong class="font-semibold text-ink tabular-nums">{{ quantity(product.stock_items[0].quantity) }} {{ product.stock_items[0].base_unit }}</strong>
            </div>
            <div class="grid gap-1.5 min-w-0">
              <label class="text-[.85rem] font-semibold text-ink" for="cash-manual-qty">Jumlah ({{ threadUnit }})</label>
              <input class="min-h-11 w-full min-w-0 rounded-lg border border-control-border bg-white px-3 py-2.5 text-inherit tabular-nums" id="cash-manual-qty" v-model="draft.singleQty" name="single_qty" inputmode="decimal" placeholder="Masukkan jumlah" required>
            </div>
          </template>

          <!-- Detail timbangan manual (khusus Benang Kiloan / WEIGHED) -->
          <div v-if="weighed" class="grid w-full grid-cols-2 items-end gap-3 max-[480px]:grid-cols-1">
            <label class="grid min-w-0 gap-1.5 text-[.85rem] font-semibold text-ink">
              Harga per kg (Rp)
              <input class="min-h-11 w-full min-w-0 rounded-lg border border-control-border bg-white px-3 py-2.5 font-normal text-inherit tabular-nums" v-model="draft.pricePerKg" name="unit_price_idr" inputmode="decimal" placeholder="Contoh: 58000" required>
            </label>
            <label class="grid min-w-0 gap-1.5 text-[.85rem] font-semibold text-ink">
              Hasil timbang (kg)
              <input class="min-h-11 w-full min-w-0 rounded-lg border border-control-border bg-white px-3 py-2.5 font-normal text-inherit tabular-nums" v-model="draft.weighedKg" name="weighed_kg" inputmode="decimal" placeholder="Contoh: 0,45" required>
            </label>
          </div>

          <!-- Harga jual manual (langsung dari layar timbangan atau harga kasir) -->
          <div class="grid gap-1.5 min-w-0">
            <label class="text-[.85rem] font-semibold text-ink" for="cash-selling-price">Harga jual (Rp)</label>
            <input class="min-h-11 w-full min-w-0 rounded-lg border border-control-border bg-white px-3 py-2.5 text-inherit tabular-nums" id="cash-selling-price" v-model="draft.sellingPrice" name="subtotal_idr" inputmode="numeric" placeholder="Masukkan harga jual" required>
            <small class="text-[.78rem] text-ink-muted">
              {{ weighed ? 'Isi sesuai total harga jual yang tertera di timbangan.' : 'Harga jual total yang langsung masuk ke tagihan transaksi.' }}
            </small>
          </div>
        </template>

        <p v-if="error" class="m-0 rounded-xl border border-action-red/20 bg-status-cancelled-bg px-3.5 py-2.5 text-[.85rem] text-action-red" role="alert">{{ error }}</p>
      </div>

      <footer class="flex-none flex flex-wrap items-center justify-end gap-2.5 border-t border-border-subtle bg-surface px-5 py-3.5 sm:px-6 max-[480px]:grid max-[480px]:grid-cols-2">
        <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 danger min-h-11 border rounded-lg py-2.5
          px-4 font-semibold bg-action-red text-white border-action-red
          [&:hover:not(:disabled)]:brightness-90" type="button" @click="cancel">Batal</button>
        <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary min-h-11 border border-primary rounded-lg
          py-2.5 px-4 font-semibold bg-primary text-white" :disabled="!thread && (!selectedUnit || !regularStock)">Simpan</button>
      </footer>
    </form>
  </dialog>
</template>
