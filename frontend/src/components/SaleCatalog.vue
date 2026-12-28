<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { Package, Search } from '@lucide/vue'
import { quantity, rupiah, unitName } from '../format.js'
import { managerError } from '../manager.js'
import { useSessionApi } from '../session.js'
import SearchEmptyState from './SearchEmptyState.vue'

defineProps({ disabled: Boolean })
defineEmits(['choose'])

const PAGE_SIZE = 16

const { request } = useSessionApi()
const rows = ref([])
const total = ref(0)
const page = ref(1)
const query = ref('')
const loading = ref(false)
const loadingMore = ref(false)
const error = ref('')
const loadMoreError = ref('')
const listScroll = ref(null)
const failedPhotos = ref(new Set())
const hasMore = computed(() => rows.value.length < total.value)

let activeController
let timer

async function loadPage(targetPage, { append = false } = {}) {
  activeController?.abort()
  const controller = new AbortController()
  activeController = controller
  if (append) {
    loadingMore.value = true
    loadMoreError.value = ''
  } else {
    loading.value = true
    error.value = ''
    loadMoreError.value = ''
  }
  const params = new URLSearchParams()
  const q = query.value.trim()
  if (q) params.set('q', q)
  params.set('limit', String(PAGE_SIZE))
  params.set('page', String(targetPage))
  try {
    const response = await request(`/products?${params}`, { signal: controller.signal, page: true })
    if (controller.signal.aborted) return
    const items = Array.isArray(response.data) ? response.data : []
    if (append) {
      const seen = new Set(rows.value.map((item) => item.id))
      rows.value = [...rows.value, ...items.filter((item) => !seen.has(item.id))]
    } else {
      rows.value = items
      if (listScroll.value) listScroll.value.scrollTop = 0
    }
    total.value = Number(response.pagination?.total ?? rows.value.length)
    page.value = targetPage
  } catch (err) {
    if (controller.signal.aborted) return
    const msg = managerError(err)
    if (append) loadMoreError.value = msg
    else error.value = msg
  } finally {
    if (activeController === controller) {
      loading.value = false
      loadingMore.value = false
    }
  }
}

function run() {
  clearTimeout(timer)
  return loadPage(1, { append: false })
}

function schedule() {
  clearTimeout(timer)
  if (!query.value.trim()) {
    run()
    return
  }
  timer = setTimeout(run, 250)
}

function loadMore() {
  if (loading.value || loadingMore.value || !hasMore.value) return
  return loadPage(page.value + 1, { append: true })
}

watch(query, schedule)
onMounted(run)
onUnmounted(() => {
  clearTimeout(timer)
  activeController?.abort()
})

function priceLabel(product) {
  if (product.kind === 'THREAD') {
    return product.pricing_mode === 'MANUAL' ? 'Harga eceran' : 'Harga saat ditimbang'
  }
  const from = product.price_from_idr
  if (!from) return 'Belum ada satuan jual aktif'
  const range = product.price_to_idr && product.price_to_idr !== from
    ? `${rupiah(from)} – ${rupiah(product.price_to_idr)}`
    : rupiah(from)
  const units = Number(product.sale_unit_count ?? 0)
  if (units > 1) return `${range} · ${units} satuan`
  return range
}

function unitLabel(product) {
  if (product.kind === 'THREAD') return product.stock_item_count > 1 ? `${product.stock_item_count} pilihan warna` : ''
  if (product.sale_unit_count === 1 && product.sale_unit_factor && Number(product.sale_unit_factor) !== 1 && product.base_unit) {
    return `1 ${unitName(product.sale_unit_label)} = ${quantity(product.sale_unit_factor)} ${product.base_unit}`
  }
  return ''
}

const soldOut = (product) => product.has_stock === false || (product.stock_total != null && Number(product.stock_total) === 0)
</script>

<template>
  <section class="panel stack catalog mb-4 grid gap-3.5 rounded-2xl border border-border-subtle bg-surface p-[clamp(16px,1.6vw,24px)] shadow-card wrap-anywhere @container" aria-label="Katalog produk">
    <header class="catalog-toolbar grid w-full gap-1.5">
      <div class="flex flex-wrap items-baseline justify-between gap-2">
        <label class="text-[.875rem] font-semibold text-ink" for="sale-search">Cari nama produk</label>
        <p v-if="total > 0" class="m-0 text-[.8rem] text-ink-muted tabular-nums" aria-live="polite">
          Menampilkan {{ rows.length }} dari {{ total }} produk
        </p>
      </div>
      <div class="catalog-search relative">
        <Search class="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-ink-muted" :size="18" aria-hidden="true" />
        <input class="min-h-11.5 w-full min-w-0 rounded-lg border border-control-border bg-white px-3 py-2.5 ps-10.5 text-inherit" v-model="query" id="sale-search" type="search" maxlength="160" placeholder="Contoh: benang putih">
      </div>
    </header>

    <div v-if="rows.length" ref="listScroll"
      class="catalog-scroll w-full overflow-y-auto overscroll-contain border-t border-border-subtle pt-3.5 max-h-[min(34rem,calc(100dvh_-_17.5rem))] max-[740px]:max-h-[58dvh] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
      :aria-busy="loading || loadingMore">
      <ul class="catalog-grid m-0 grid w-full list-none grid-cols-[repeat(auto-fill,minmax(min(100%,9.5rem),1fr))] gap-3 p-0 max-[641px]:grid-cols-2 max-[641px]:gap-2">
        <li v-for="product in rows" :key="product.id">
          <button class="catalog-card flex h-full w-full cursor-pointer flex-col items-stretch rounded-xl border border-border bg-surface p-2 text-left text-ink transition-[border-color,background-color] duration-150 hover:not-disabled:border-accent hover:not-disabled:bg-surface-hover disabled:cursor-not-allowed disabled:opacity-75 motion-reduce:transition-none"
            :disabled="disabled || soldOut(product)" :aria-label="`${soldOut(product) ? 'Stok habis:' : 'Buka formulir'} ${product.name}`" @click="$emit('choose', product.id)">
            <span class="catalog-photo grid aspect-[4_/_3] place-items-center overflow-hidden rounded-lg bg-canvas-subtle text-ink-muted max-[641px]:aspect-[3_/_2]">
              <img v-if="product.photo_url && !failedPhotos.has(product.photo_url)" class="h-full w-full object-contain" :src="product.photo_url" alt="" width="320" height="240" loading="lazy" @error="failedPhotos.add(product.photo_url)">
              <Package v-else :size="34" :stroke-width="1.4" aria-hidden="true" />
            </span>
            <span class="catalog-product grid min-w-0 gap-1 break-words pb-1.5 pe-1 ps-1 pt-2.5">
              <strong class="line-clamp-2 font-semibold leading-snug">{{ product.name }}</strong>
              <span class="catalog-price text-[.875rem] font-medium text-ink tabular-nums">{{ priceLabel(product) }}</span>
              <small v-if="!soldOut(product) && product.base_unit && product.stock_total != null" class="mt-0 block text-muted">Stok: {{ quantity(product.stock_total) }} {{ product.base_unit }}</small>
              <small v-else-if="soldOut(product)" class="catalog-sold-out mt-0 block font-semibold text-ink-muted">Stok habis</small>
              <small v-if="unitLabel(product)" class="mt-0 block text-muted">{{ unitLabel(product) }}</small>
            </span>
          </button>
        </li>
      </ul>

      <div v-if="loadMoreError" class="mt-3.5 grid justify-items-center gap-2 rounded-xl border border-action-red/20 bg-status-cancelled-bg p-3 text-center" role="alert">
        <p class="m-0 text-[.84rem] text-action-red">{{ loadMoreError }}</p>
        <button type="button" class="min-h-10 cursor-pointer rounded-lg border border-control-border bg-surface px-3.5 py-1.5 text-[.83rem] font-semibold text-ink hover:bg-surface-hover" @click="loadMore">Coba muat lagi</button>
      </div>

      <div v-else-if="hasMore" class="mt-4 flex justify-center pb-1">
        <button type="button" class="inline-flex min-h-11 cursor-pointer items-center justify-center gap-2 rounded-lg border border-control-border bg-surface px-4 py-2 text-[.85rem] font-semibold text-ink transition-colors duration-150 hover:not-disabled:bg-surface-hover disabled:cursor-not-allowed disabled:opacity-65 motion-reduce:transition-none"
          :disabled="loadingMore || loading" @click="loadMore">
          <span v-if="loadingMore" class="inline-block h-4 w-4 rounded-full border-2 border-current border-e-transparent animate-spin [animation-duration:.7s] motion-reduce:animate-none" aria-hidden="true"></span>
          {{ loadingMore ? 'Memuat lebih banyak…' : `Muat lebih banyak (${rows.length} dari ${total})` }}
        </button>
      </div>
    </div>

    <SearchEmptyState v-else-if="!loading && !error" :query="query.trim()"
      :title="query.trim() ? 'Barang tidak ditemukan' : 'Belum ada produk'"
      :hint="query.trim() ? 'Periksa ejaan atau hapus kata kunci untuk menampilkan semua produk.' : 'Belum ada produk aktif yang siap dijual di katalog.'" />

    <div v-if="error" class="grid w-full justify-items-start gap-3" role="alert">
      <p class="m-0 error text-action-red">{{ error }}</p>
      <button type="button" class="secondary min-h-11 cursor-pointer rounded-lg border border-control-border bg-surface px-4 py-2 font-semibold text-ink hover:bg-surface-hover" @click="run">Coba lagi</button>
    </div>
    <p v-else-if="loading && !rows.length" class="m-0 text-[.85rem] text-ink-muted" role="status">Memuat katalog produk</p>
  </section>
</template>
