<script setup>
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import SaleCatalog from '../components/SaleCatalog.vue'
import SaleItemForm from '../components/SaleItemForm.vue'
import SaleLineSummary from '../components/SaleLineSummary.vue'
import SaleRecovery from '../components/SaleRecovery.vue'
import { ArrowLeft, Info, Pencil, ShoppingBasket, Trash2 } from '@lucide/vue'
import { stockNeeded } from '../cash.js'
import { quantity, rupiah, unitName } from '../format.js'
import { saleMethods } from '../sales.js'
import { useSessionApi } from '../session.js'
import { cartError, useSaleCart } from '../useSaleCart.js'

const props = defineProps({ correction: { type: Object, default: null } })
const { request } = useSessionApi()
const {
  entries, pending, recovering, preview, method, error, conflict, shortages,
  canReview, payable, previewing, saving, checking, retryReady, recoveryMessage,
  refreshPreview, changeEntries, reviewChanges, checkResult, save, retry,
} = useSaleCart(props.correction)
const editor = ref(null)
const loadingProduct = ref(false)
const productError = ref('')
const cartTitle = ref(null)
const reviewTitle = ref(null)
const cartPanel = ref(null)
const cartVisible = ref(false)
const checkoutReady = computed(() => payable.value && !previewing.value && !loadingProduct.value && !editor.value)
const correctionDelta = computed(() => {
  if (!props.correction || !preview.value) return null
  try {
    return BigInt(preview.value.total_idr) - BigInt(props.correction.total_idr)
  } catch {
    return null
  }
})
const correctionDeltaLabel = computed(() => {
  if (correctionDelta.value === null) return ''
  if (correctionDelta.value === 0n) return 'Tidak berubah'
  if (correctionDelta.value > 0n) return `+${rupiah(correctionDelta.value.toString())}`
  return `-${rupiah((-correctionDelta.value).toString())}`
})
const confirmLabel = computed(() => {
  if (method.value === 'CASH') return 'Konfirmasi Tunai'
  if (method.value === 'TRANSFER') return 'Simpan Transfer'
  return 'Konfirmasi Pembayaran'
})
const paymentHint = computed(() => {
  if (!entries.value.length) return 'Tambahkan produk ke keranjang sebelum mengonfirmasi.'
  if (!method.value) return 'Pilih metode pembayaran untuk melanjutkan.'
  if (previewing.value) return 'Menghitung total…'
  if (!preview.value) return 'Muat ulang pratinjau untuk melanjutkan.'
  if (shortages.value.length) return 'Stok belum cukup. Perbaiki keranjang untuk melanjutkan.'
  if (preview.value.total_idr === '0') return 'Total harus lebih dari Rp0 untuk melanjutkan.'
  if (loadingProduct.value || editor.value) return 'Selesaikan perubahan keranjang untuk melanjutkan.'
  return method.value === 'CASH' ? 'Terima uang tunai sebelum mengonfirmasi.' : 'Dana masuk diperiksa nanti di Cek Transfer.'
})
const showCheckoutBar = computed(() => entries.value.length > 0
  && !recovering.value && !editor.value && !cartVisible.value && !conflict.value)
const itemNames = computed(() => new Map(entries.value.flatMap((entry) =>
  entry.stock.map((stock) => [stock.id, stock.color ? `${entry.name} · ${stock.color}` : entry.name]),
)))
const previousItem = computed(() => conflict.value?.items[conflict.value?.context?.line_index])
const previousUnit = computed(() => {
  const stockId = conflict.value?.context?.stock_item_id
  return stockId
    ? previousItem.value?.colors?.find((color) => color.stock_item_id === stockId)?.expected_stock_unit
    : previousItem.value?.expected_stock_unit
})
let productRequest
let lastChoice

async function choose(productId, index = null) {
  if (pending.value || editor.value) return
  lastChoice = { productId, index }
  productRequest?.abort()
  const controller = new AbortController()
  productRequest = controller
  loadingProduct.value = true
  productError.value = ''
  try {
    const product = await request(`/products/${productId}`, { signal: controller.signal })
    if (!controller.signal.aborted) editor.value = { product, index }
  } catch (err) {
    if (controller.signal.aborted) return
    const historical = entries.value[index]?.historical
    if (historical && err.status === 404) {
      editor.value = { product: { id: productId, kind: 'REGULAR', name: historical.product_name, sale_units: [], stock_items: [] }, index }
    } else productError.value = cartError(err)
  } finally {
    if (productRequest === controller) loadingProduct.value = false
  }
}

function focusSearch() {
  document.getElementById('sale-search')?.focus()
}

function focusCart() {
  cartTitle.value?.focus()
}

function closeEditor() {
  editor.value = null
  nextTick(focusSearch)
}

function saveItem(entry) {
  const index = editor.value.index
  const next = [...entries.value]
  if (index === null) next.push({ ...entry, _key: crypto.randomUUID() })
  else next[index] = { ...entry, _key: entries.value[index]?._key ?? crypto.randomUUID() }
  changeEntries(next)
  closeEditor()
}

function removeItem(index) {
  productError.value = ''
  changeEntries(entries.value.filter((_, position) => position !== index))
}

watch(conflict, (value) => { if (value) reviewTitle.value?.focus() }, { flush: 'post' })
let cartObserver
onMounted(() => {
  cartObserver = new IntersectionObserver(([entry]) => { cartVisible.value = entry.isIntersecting })
  cartObserver.observe(cartPanel.value)
  if (!pending.value && window.matchMedia?.('(min-width: 768px) and (pointer: fine)').matches) focusSearch()
})
onUnmounted(() => { productRequest?.abort(); cartObserver?.disconnect() })
</script>

<template>
  <main class="page-width dashboard sale-page w-[min(calc(100%_-_2rem),72rem)] mx-auto py-[clamp(20px,3vw,36px)] @container
    @max-[740px]:[&.sale-page_:is(input,select,textarea,button,summary)]:scroll-mb-[116px]">
    <div class="dashboard-heading flex items-start justify-between
      gap-2.5 flex-wrap mb-5 [&_h1+p]:mt-1.5 [&_h1+p]:text-ink-muted">
      <div v-if="correction" class="stack grid w-full gap-3 justify-items-start">
        <RouterLink class="-ms-1.5 inline-flex min-h-10 items-center gap-1.5 rounded-lg px-1.5 text-[.86rem] font-medium text-accent no-underline transition-colors duration-150 hover:bg-surface-hover hover:underline motion-reduce:transition-none" to="/transaksi/transfer">
          <ArrowLeft :size="16" aria-hidden="true" />Kembali ke Cek Transfer
        </RouterLink>
        <div class="flex flex-wrap items-center gap-2.5">
          <h1 class="m-0 text-[clamp(1.5rem,3vw,2rem)] tracking-[-.035em] leading-[1.15]">Koreksi Pesanan {{ correction.sale_number }}</h1>
          <span class="inline-flex items-center rounded-full border border-status-pending/25 bg-status-pending-bg px-2.5 py-0.5 text-[.78rem] font-semibold text-status-pending tabular-nums">Mode Koreksi · Revisi {{ correction.revision }}</span>
        </div>
        <p class="m-0 flex w-full items-start gap-2.5 rounded-xl border border-status-pending/20 bg-status-pending-bg px-3.5 py-2.5 text-[.84rem] leading-relaxed text-status-pending">
          <Info class="mt-0.5 flex-none" :size="16" aria-hidden="true" />
          <span>Perubahan hanya memperbarui pesanan Transfer yang menunggu konfirmasi. Total sebelumnya <strong class="font-semibold tabular-nums">{{ rupiah(correction.total_idr) }}</strong> — cocokkan kembali nominal dana sebelum konfirmasi.</span>
        </p>
      </div>
      <h1 class="m-0 text-[clamp(1.5rem,3vw,2rem)] tracking-[-.035em] leading-[1.15]" v-else>Katalog Produk</h1>
    </div>

    <SaleRecovery v-if="recovering" :saving="saving" :checking="checking" :message="recoveryMessage" :retry-ready="retryReady"
      :total="pending?.body?.expected_total_idr" @check="checkResult" @retry="retry" />

    <div class="sale-layout grid grid-cols-1 gap-4 items-start @min-[740px]:grid-cols-[minmax(0,1fr)_minmax(17rem,32%)]
      @min-[740px]:gap-5">
      <div v-if="!recovering">
        <SaleCatalog :disabled="!!editor || loadingProduct || saving" @choose="choose" />
        <p v-if="loadingProduct" class="m-0 notice bg-white border border-border rounded-xl p-4 wrap-anywhere mb-4 [&_button]:mt-[.5rem]" role="status">Memuat detail produk…</p>
        <div v-if="productError" class="notice bg-white border border-border rounded-xl p-4 wrap-anywhere mb-4 [&_button]:mt-[.5rem]">
          <p class="m-0 error text-action-red" role="alert">{{ productError }}</p>
          <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary border rounded-lg py-2.5
            px-4 font-semibold bg-surface text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" @click="choose(lastChoice.productId, lastChoice.index)">Coba lagi</button>
        </div>
        <SaleItemForm v-if="editor" :product="editor.product" :entry="entries[editor.index] ?? null" @save="saveItem" @cancel="closeEditor" />
      </div>

      <div>
        <section ref="cartPanel" class="panel cart bg-surface border border-border-subtle rounded-2xl shadow-card wrap-anywhere mb-4 grid gap-4 tabular-nums
          p-[clamp(16px,2vw,24px)] [&.cart_.cash-entry]:grid-cols-1 [&.cart_.cash-entry]:justify-items-stretch
          [&.cart_.cash-entry]:py-3 [&.cart_.cash-entry>:first-child]:min-w-0 [&.cart>.primary]:w-full
          [&.cart_.entries]:m-0 [&.cart_.entries>.cash-entry+.cash-entry]:border-t
          [&.cart_.entries>.cash-entry+.cash-entry]:border-dashed
          [&.cart_.entries>.cash-entry+.cash-entry]:border-t-border-subtle" aria-labelledby="cash-cart">
          <div class="cart-heading flex flex-wrap items-baseline justify-between gap-2 border-b border-b-border pb-3
            [&.cart-heading_span]:text-[.875rem] [&.cart-heading_span]:text-ink-muted">
            <h2 class="m-0 text-[1.1rem]" id="cash-cart" ref="cartTitle" tabindex="-1">{{ correction ? 'Keranjang Koreksi' : 'Keranjang' }}</h2>
            <span>{{ entries.length }} item</span>
          </div>
          <div v-if="!entries.length" class="cart-empty grid justify-items-center content-center min-h-[11rem] gap-1.5 text-center [&.cart-empty_svg]:mb-2
            [&.cart-empty_svg]:text-ink-muted [&.cart-empty_p]:text-ink-muted [&.cart-empty_p]:text-[.875rem]">
            <ShoppingBasket :size="34" :stroke-width="1.4" aria-hidden="true" />
            <strong>Keranjang kosong</strong>
            <p class="m-0">Pilih produk dari katalog untuk mulai.</p>
          </div>
          <TransitionGroup v-else name="cart-item" tag="ul" class="entries list-none m-0 p-0 [&_li]:py-[.55rem] [&_li+li]:border-t [&_li+li]:border-t-border [&_li]:flex
            [&_li]:items-center [&_li]:justify-between [&_li]:gap-[.8rem] [&>.cash-entry]:grid
            [&>.cash-entry]:justify-items-start">
            <li v-for="(entry, index) in entries" :key="entry._key ?? index" class="cash-entry">
              <SaleLineSummary v-if="preview" :line="preview.items[index]" />
              <div v-else>
                <strong>{{ entry.name }}</strong>
                <p class="m-0" v-if="entry.item.kind === 'REGULAR'">{{ quantity(entry.item.quantity) }} {{ unitName(entry.label) }}</p>
                <p class="m-0" v-for="color in entry.item.colors" v-else :key="color.stock_item_id">{{ itemNames.get(color.stock_item_id) }}: {{ quantity(color.weight) }} {{ unitName(entry.label) }}</p>
              </div>
              <p v-for="stock in shortages.filter(s => entry.stock.some(item => item.id === s.stock_item_id))" :key="stock.stock_item_id" class="m-0 error text-action-red" role="alert">
                Stok tidak cukup: {{ itemNames.get(stock.stock_item_id) }}. Perlu {{ quantity(stock.required) }} {{ stock.base_unit }} untuk keranjang ini, tersedia {{ quantity(stock.available) }}.
              </p>
              <div v-if="!recovering" class="cart-item-actions flex items-center justify-end gap-1 mt-1 [&.cart-item-actions_button]:inline-grid
                [&.cart-item-actions_button]:place-items-center [&.cart-item-actions_button]:w-9
                [&.cart-item-actions_button]:h-9 max-sm:[&.cart-item-actions_button]:w-11 max-sm:[&.cart-item-actions_button]:h-11 [&.cart-item-actions_button]:p-0 [&.cart-item-actions_button]:border-0
                [&.cart-item-actions_button]:rounded-lg [&.cart-item-actions_button]:bg-transparent
                [&.cart-item-actions_button]:shadow-none [&.cart-item-actions_button]:text-muted
                [&.cart-item-actions_button.secondary]:inline-grid [&.cart-item-actions_button.secondary]:place-items-center
                [&.cart-item-actions_button.secondary]:w-9 [&.cart-item-actions_button.secondary]:h-9
                max-sm:[&.cart-item-actions_button.secondary]:w-11 max-sm:[&.cart-item-actions_button.secondary]:h-11
                [&.cart-item-actions_button.secondary]:p-0 [&.cart-item-actions_button.secondary]:border-0
                [&.cart-item-actions_button.secondary]:rounded-lg [&.cart-item-actions_button.secondary]:bg-transparent
                [&.cart-item-actions_button.secondary]:shadow-none [&.cart-item-actions_button.secondary]:text-accent
                [&.cart-item-actions_button.danger]:inline-grid [&.cart-item-actions_button.danger]:place-items-center
                [&.cart-item-actions_button.danger]:w-9 [&.cart-item-actions_button.danger]:h-9
                max-sm:[&.cart-item-actions_button.danger]:w-11 max-sm:[&.cart-item-actions_button.danger]:h-11
                [&.cart-item-actions_button.danger]:p-0 [&.cart-item-actions_button.danger]:border-0
                [&.cart-item-actions_button.danger]:rounded-lg [&.cart-item-actions_button.danger]:bg-transparent
                [&.cart-item-actions_button.danger]:shadow-none [&.cart-item-actions_button.danger]:text-action-red
                [&.cart-item-actions_button.secondary:hover:not(:disabled)]:bg-surface-selected
                [&.cart-item-actions_button.secondary:hover:not(:disabled)]:text-accent
                [&.cart-item-actions_button:hover:not(:disabled)]:shadow-none
                [&.cart-item-actions_button.danger:hover:not(:disabled)]:bg-action-red-soft
                [&.cart-item-actions_button.danger:hover:not(:disabled)]:text-action-red">
                <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary border rounded-lg py-2.5
                  px-4 font-semibold bg-surface text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" :disabled="!!editor || loadingProduct || saving" :aria-label="`Ubah item ${index + 1}: ${entry.name}`" title="Ubah item" @click="choose(entry.item.product_id, index)"><Pencil :size="18" aria-hidden="true" /></button>
                <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 danger border rounded-lg py-2.5
                  px-4 font-semibold bg-action-red text-surface border-action-red focus-visible:outline-action-red
                 " :disabled="!!editor || loadingProduct || saving" :aria-label="`Hapus item ${index + 1}: ${entry.name}`" title="Hapus item" @click="removeItem(index)"><Trash2 :size="18" aria-hidden="true" /></button>
              </div>
            </li>
          </TransitionGroup>
          <p class="m-0" v-if="previewing" role="status">Menghitung total…</p>
          <p v-if="error" role="alert" class="m-0 error text-action-red">{{ error }}</p>
          <div v-if="shortages.some(s => !itemNames.has(s.stock_item_id))" class="stack grid gap-3.5 justify-items-start [&>.table-scroll]:w-full [&>.entries]:w-full" role="alert">
            <strong>Stok tidak cukup</strong>
            <ul class="sale-stock-lines mt-[.35rem] mr-0 mb-0 ml-0 ps-[1.3rem] [&_li]:py-[.2rem]">
              <li v-for="stock in shortages.filter(s => !itemNames.has(s.stock_item_id))" :key="stock.stock_item_id">
                {{ itemNames.get(stock.stock_item_id) ?? `Stok #${stock.stock_item_id}` }}:
                perlu {{ quantity(stock.required) }} {{ stock.base_unit }}, tersedia {{ quantity(stock.available) }} {{ stock.base_unit }}.
              </li>
            </ul>
          </div>
          <div v-if="correction && preview && !previewing" class="grid gap-1.5 border-t border-t-control-border pt-3.5 text-[.88rem] tabular-nums" role="status">
            <div class="flex items-baseline justify-between gap-2 text-ink-muted">
              <span>Total sebelumnya</span>
              <span>{{ rupiah(correction.total_idr) }}</span>
            </div>
            <div class="flex items-baseline justify-between gap-2 text-ink">
              <span class="font-medium">Total terbaru</span>
              <strong class="text-[clamp(1.35rem,2.6vw,1.75rem)] font-semibold leading-[1.2]">{{ rupiah(preview.total_idr) }}</strong>
            </div>
            <div v-if="correctionDelta !== null" class="flex items-baseline justify-between gap-2 border-t border-dashed border-border-subtle pt-1.5 text-[.84rem]">
              <span class="text-ink-muted">Selisih</span>
              <span class="font-semibold" :class="correctionDelta === 0n ? 'text-ink-muted' : correctionDelta > 0n ? 'text-accent' : 'text-action-red'">{{ correctionDeltaLabel }}</span>
            </div>
          </div>
          <p v-else-if="preview && !previewing" class="m-0 cart-total flex flex-wrap items-baseline justify-between gap-2 pt-4 border-t border-t-control-border
            font-medium [&.cart-total_strong]:text-[clamp(1.4rem,3vw,2rem)] [&.cart-total_strong]:leading-[1.2]
            [&.cart-total_strong]:ms-auto" role="status">Total <strong>{{ rupiah(preview.total_idr) }}</strong></p>
          <template v-if="preview">
            <p v-if="preview.total_idr === '0'" class="m-0 error text-action-red">Total harus lebih dari Rp0. Ubah jumlah atau harga acuan untuk melanjutkan.</p>
            <details v-if="preview.stock_requirements.length && !recovering">
              <summary>Kebutuhan stok gabungan</summary>
              <ul class="sale-stock-lines mt-[.35rem] mr-0 mb-0 ml-0 ps-[1.3rem] [&_li]:py-[.2rem]">
                <li v-for="stock in preview.stock_requirements" :key="stock.stock_item_id">
                  {{ itemNames.get(stock.stock_item_id) }}: perlu {{ quantity(stock.required) }} {{ stock.base_unit }}, tersedia {{ quantity(stock.available) }} {{ stock.base_unit }}.
                </li>
              </ul>
            </details>
          </template>
          <button v-if="entries.length && !recovering && !conflict && (!preview || shortages.length)" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary border rounded-lg py-2.5
            px-4 font-semibold bg-surface text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" :disabled="previewing || !!editor || saving" @click="refreshPreview">{{ preview ? 'Periksa ulang stok' : 'Muat pratinjau' }}</button>
          <div v-if="correction && !recovering" class="grid grid-cols-2 gap-2.5 pt-1">
            <RouterLink to="/transaksi/transfer" class="inline-flex min-h-11 items-center justify-center rounded-lg border border-action-red bg-action-red px-4 py-2 font-semibold text-white no-underline transition-[filter,transform] duration-150 hover:brightness-90 active:translate-y-px motion-reduce:transition-none">Batal</RouterLink>
            <button type="button" class="inline-flex min-h-11 cursor-pointer items-center justify-center gap-2 rounded-lg border border-primary bg-primary px-4 py-2 font-semibold text-white transition-[box-shadow,transform] duration-150 active:not-disabled:translate-y-px disabled:cursor-not-allowed disabled:opacity-65 motion-reduce:transition-none"
              :class="{ 'is-busy': saving }" :disabled="!preview || !canReview || !!editor || loadingProduct || saving" @click="save()">
              <span v-if="saving" class="spinner inline-block h-4 w-4 rounded-full border-2 border-current border-e-transparent animate-spin [animation-duration:.7s] motion-reduce:animate-none" aria-hidden="true"></span>
              {{ saving ? 'Menyimpan…' : 'Simpan Koreksi' }}
            </button>
          </div>
          <template v-else-if="!correction && !conflict && !recovering">
            <p v-if="!entries.length" class="m-0 cart-total flex flex-wrap items-baseline justify-between gap-2 pt-4 border-t border-t-control-border
              font-medium [&.cart-total_strong]:text-[clamp(1.4rem,3vw,2rem)] [&.cart-total_strong]:leading-[1.2]
              [&.cart-total_strong]:ms-auto">Total <strong>{{ rupiah(0) }}</strong></p>
            <div class="checkout-payment grid gap-3 [&.checkout-payment_p]:text-ink-muted [&.checkout-payment_p]:text-[.875rem]">
              <div v-if="entries.length" class="sale-field grid gap-2 min-w-0 max-w-full">
                <label class="font-semibold" for="sale-method">Metode pembayaran</label>
                <select class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0 w-full"
                  id="sale-method" v-model="method" :disabled="saving">
                  <option :value="null" disabled>Pilih metode pembayaran</option>
                  <option v-for="(label, code) in saleMethods" :key="code" :value="code">{{ label }}</option>
                </select>
              </div>
              <p class="m-0">{{ paymentHint }}</p>
              <button type="button" class="cursor-pointer disabled:cursor-not-allowed border border-primary rounded-lg py-2.5 px-4 font-semibold
                bg-primary text-white [&.is-busy]:cursor-wait"
                :class="{ 'is-busy': saving }"
                :disabled="!checkoutReady || !method || saving" @click="save()">
                <span v-if="saving" class="spinner inline-block w-[1em] h-[1em] me-[.4rem] align-[-.12em] border-[2px] border-current border-e-transparent
                  rounded-full animate-spin [animation-duration:.7s] motion-reduce:animate-none
                  motion-reduce:border-e-transparent" aria-hidden="true"></span>{{ saving ? 'Menyimpan…' : confirmLabel }}
              </button>
            </div>
          </template>
        </section>

        <section v-if="conflict && !recovering" class="panel stack bg-white border border-border rounded-xl p-4 wrap-anywhere mb-4 grid gap-3.5
          justify-items-start [&>.table-scroll]:w-full [&>.entries]:w-full" aria-labelledby="cash-review">
          <h2 class="m-0 text-[1.1rem]" id="cash-review" ref="reviewTitle" tabindex="-1">Tinjau perubahan barang</h2>
          <p class="m-0" v-if="previousItem">{{ entries[conflict.context.line_index]?.name }}</p>
          <ul v-if="conflict.context" class="sale-stock-lines mt-[.35rem] mr-0 mb-0 ml-0 ps-[1.3rem] [&_li]:py-[.2rem]">
            <li v-if="conflict.context.current_unit_price_idr && previousItem?.expected_unit_price_idr && conflict.context.current_unit_price_idr !== previousItem.expected_unit_price_idr">
              Harga per satuan: {{ rupiah(previousItem.expected_unit_price_idr) }} → {{ rupiah(conflict.context.current_unit_price_idr) }}.
            </li>
            <li v-if="conflict.context.current_stock_factor && previousItem?.expected_stock_factor && conflict.context.current_stock_factor !== previousItem.expected_stock_factor">
              Faktor stok: {{ quantity(previousItem.expected_stock_factor) }} → {{ quantity(conflict.context.current_stock_factor) }}.
            </li>
            <li v-if="conflict.context.current_stock_unit && conflict.context.current_stock_unit !== previousUnit">
              Satuan stok{{ conflict.context.stock_item_id ? ` ${itemNames.get(conflict.context.stock_item_id)}` : '' }}:
              {{ previousUnit }} → {{ conflict.context.current_stock_unit }}.
            </li>
            <li v-if="conflict.context.current_stock_quantity && previousItem?.expected_stock_factor && conflict.code !== 'PRICE_CHANGED'">
              Kebutuhan stok: {{ quantity(stockNeeded(previousItem.quantity, previousItem.expected_stock_factor)) }} {{ previousUnit }}
              → {{ quantity(conflict.context.current_stock_quantity) }} {{ conflict.context.current_stock_unit }}.
            </li>
            <li v-if="conflict.context.current_total_idr">
              Total: {{ rupiah(conflict.total) }} → {{ rupiah(conflict.context.current_total_idr) }}.
            </li>
          </ul>
          <p class="m-0" v-if="conflict.context?.stock_item_id">Ubah item benang dan cek ulang konversi dengan satuan stok terbaru.</p>
          <p class="m-0" v-else>Bandingkan perubahan dengan pratinjau terbaru sebelum melanjutkan.</p>
          <div v-if="conflict.context?.stock_item_id && entries[conflict.context.line_index]" class="form-row flex flex-wrap items-end gap-3">
            <button type="button" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary border border-primary rounded-lg
              py-2.5 px-4 font-semibold bg-primary text-white"
              :disabled="previewing || !!editor || loadingProduct"
              @click="choose(entries[conflict.context.line_index].item.product_id, conflict.context.line_index)">Ubah item bermasalah</button>
          </div>
          <div v-else-if="!conflict.context?.stock_item_id" class="form-row flex flex-wrap items-end gap-3 [&_label]:grid [&_label]:gap-2 [&_label]:min-w-0 [&_label]:max-w-full
            [&_.form-message]:flex-[0_0_100%] [dialog_&:has(>button)]:w-full [dialog_&:has(>button)]:justify-end
            [dialog_&:has(>button)]:gap-2">
            <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary border rounded-lg py-2.5
              px-4 font-semibold bg-surface text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" :disabled="previewing || !!editor" @click="refreshPreview">Muat pratinjau terbaru</button>
            <button v-if="preview" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary border border-primary rounded-lg
              py-2.5 px-4 font-semibold bg-primary text-white" :disabled="previewing || !!editor" @click="reviewChanges">Gunakan perubahan</button>
          </div>
        </section>

        <p v-if="!recovering && (conflict || (error && shortages.length))" class="m-0 notice bg-white border border-border rounded-xl p-4 wrap-anywhere mb-4 [&_button]:mt-[.5rem]">Jika uang sudah diterima, selesaikan penyesuaian pembayaran secara manual sebelum mencoba lagi.</p>
      </div>
    </div>

    <section v-if="showCheckoutBar" class="checkout-bar hidden @max-[740px]:flex @max-[740px]:flex-wrap @max-[740px]:items-center
      @max-[740px]:justify-between @max-[740px]:gap-y-2.5 @max-[740px]:gap-x-4 @max-[740px]:sticky
      @max-[740px]:bottom-0 @max-[740px]:z-[4] @max-[740px]:mt-4 @max-[740px]:pt-3 @max-[740px]:pr-3.5
      @max-[740px]:pb-[calc(12px_+_env(safe-area-inset-bottom,0px))] @max-[740px]:pl-3.5 @max-[740px]:bg-surface
      @max-[740px]:border @max-[740px]:border-border @max-[740px]:rounded-xl
      @max-[740px]:shadow-[0_-6px_20px_#1719231f]
      @max-[740px]:[&.checkout-bar>:is(.primary,.secondary)]:flex-[0_0_auto] @max-[740px]:[&.checkout-bar>:is(.primary,.secondary)]:min-h-11 @max-[400px]:grid
      @max-[400px]:justify-items-stretch @max-[400px]:[&.checkout-bar>:is(.primary,.secondary)]:w-full" aria-label="Ringkasan keranjang">
      <div class="checkout-bar-total @max-[740px]:grid @max-[740px]:gap-0.5 @max-[740px]:min-w-0 @max-[740px]:tabular-nums
        @max-[740px]:[&.checkout-bar-total_span]:text-[.8rem] @max-[740px]:[&.checkout-bar-total_span]:text-ink-muted
        @max-[740px]:[&.checkout-bar-total_strong]:text-[1.3rem]
        @max-[740px]:[&.checkout-bar-total_strong]:leading-[1.2] @max-[740px]:[&.checkout-bar-total_small]:mt-0">
        <span>{{ entries.length }} item di keranjang</span>
        <strong v-if="preview && !previewing">{{ rupiah(preview.total_idr) }}</strong>
        <strong v-else>{{ previewing ? 'Menghitung total…' : 'Total belum tersedia' }}</strong>
        <small v-if="shortages.length" class="block mt-1 error text-action-red">Stok tidak cukup. Periksa keranjang.</small>
        <small v-else-if="preview?.total_idr === '0'" class="block mt-1 error text-action-red">Total harus lebih dari Rp0.</small>
        <small class="block text-muted mt-1" v-else-if="error">Periksa pesan di keranjang.</small>
      </div>
      <button v-if="correction" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary [&.is-busy]:cursor-wait border
        border-primary rounded-lg py-2.5 px-4 font-semibold bg-primary text-white
       " :class="{ 'is-busy': saving }" :disabled="!canReview || !!editor || loadingProduct || saving" @click="save()">
        <span v-if="saving" class="spinner inline-block w-[1em] h-[1em] me-[.4rem] align-[-.12em] border-[2px] border-current border-e-transparent
          rounded-full animate-spin [animation-duration:.7s] motion-reduce:animate-none
          motion-reduce:border-e-transparent" aria-hidden="true"></span>{{ saving ? 'Menyimpan…' : 'Simpan Koreksi' }}
      </button>
      <button v-else class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary border rounded-lg py-2.5
        px-4 font-semibold bg-surface text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" @click="focusCart">{{ checkoutReady ? 'Pilih pembayaran' : 'Lihat keranjang' }}</button>
    </section>
  </main>
</template>

