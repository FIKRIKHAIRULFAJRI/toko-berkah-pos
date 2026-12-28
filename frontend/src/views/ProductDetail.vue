<script setup>
import { onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft } from '@lucide/vue'
import { rupiah, unitName } from '../format.js'
import { activeLabel, managerError, productPricingLabel, quantity, useManagerApi } from '../manager.js'

const path = `/products/${encodeURIComponent(useRoute().params.id)}`
const router = useRouter()
const { request } = useManagerApi()
const product = ref(null)
const error = ref('')
const notFound = ref(false)
const loading = ref(true)
let activeRead

async function load() {
  activeRead?.abort()
  const current = new AbortController()
  activeRead = current
  error.value = ''
  notFound.value = false
  loading.value = true
  try {
    const detail = await request(path, { signal: current.signal })
    if (current.signal.aborted) return
    if (detail.archived) product.value = detail
    else await router.replace('/produk')
  } catch (err) {
    if (current.signal.aborted) return
    notFound.value = err.status === 404
    error.value = notFound.value ? 'Produk tidak ditemukan.' : managerError(err)
  } finally {
    if (activeRead === current) loading.value = false
  }
}

load()
onUnmounted(() => {
  activeRead?.abort()
})
</script>

<template>
  <main class="page-width dashboard product-detail w-[min(calc(100%_-_2rem),72rem)] mx-auto py-[clamp(20px,3vw,36px)]
    @container wrap-anywhere">
    <div class="dashboard-heading flex justify-between gap-2.5 flex-wrap [&_h1+p]:mt-[.6rem] [&_h1+p]:text-muted mb-5
      items-start [.manager-shell_&_h1+p:not(.status-line)]:mt-1.5
      [.manager-shell_&_h1+p:not(.status-line)]:text-ink-muted
      [.manager-shell_&_h1+p:not(.status-line)]:text-[.86rem] [.manager-shell_&_h1+p:not(.status-line)]:max-w-[75ch]">
      <div class="detail-heading grid gap-2 justify-items-start">
        <RouterLink class="text-accent back-link inline-flex items-center gap-1.5 text-[.84rem] font-medium underline-offset-3" to="/produk"><ArrowLeft :size="16" aria-hidden="true" />Daftar Produk</RouterLink>
        <h1 class="m-0 text-[clamp(1.5rem,3vw,2rem)] tracking-[-.035em] leading-[1.15]">{{ product?.name ?? 'Detail produk' }}</h1>
        <p v-if="product" class="status-line flex flex-wrap items-center gap-y-1.5 gap-x-3 m-0 text-ink-muted text-[.84rem]">
          <span class="status-chip inline-flex items-center gap-1.5 py-[.22rem] px-[.6rem] rounded-full bg-surface-hover
            text-ink-muted text-[.78rem] font-medium leading-[1.5] whitespace-nowrap before:content-[''] before:w-1.5
            before:h-1.5 before:rounded-full before:bg-current before:flex-none
            [&[data-tone='active']]:bg-status-active-bg [&[data-tone='active']]:text-status-active
            [&[data-tone='active']::before]:bg-status-active-bright [&[data-tone='inactive']]:bg-status-inactive-bg
            [&[data-tone='inactive']]:text-status-inactive [&[data-tone='pending']]:bg-status-pending-bg
            [&[data-tone='pending']]:text-status-pending">Diarsipkan</span>
          <span>{{ productPricingLabel(product) }}</span>
          <span>Data hanya dapat dibaca</span>
        </p>
      </div>
    </div>
    <div v-if="error" class="notice [&_button]:mt-[.5rem] bg-surface border border-border-subtle rounded-2xl p-[clamp(16px,1.6vw,24px)]
      shadow-card mb-4 wrap-anywhere">
      <p class="m-0 error text-action-red" role="alert">{{ error }}</p>
      <button v-if="!notFound" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary border rounded-lg py-2.5
        px-4 font-semibold bg-surface text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" @click="load">Coba lagi</button>
    </div>
    <p v-else-if="loading && !product" role="status" class="m-0 empty text-ink-muted">Memuat produk…</p>
    <template v-else-if="product">
      <p class="m-0 notice [&_button]:mt-[.5rem] bg-surface border border-border-subtle rounded-2xl
        p-[clamp(16px,1.6vw,24px)] shadow-card mb-4 wrap-anywhere" role="status">Produk ini telah diarsipkan. Data hanya dapat dibaca; riwayat transaksi dan stok tetap tersimpan.</p>
      <section class="panel stack grid gap-3.5 justify-items-start [&>.table-scroll]:w-full [&>.entries]:w-full bg-surface
        border border-border-subtle rounded-2xl p-[clamp(16px,1.6vw,24px)] shadow-card mb-4 wrap-anywhere">
        <div class="section-heading flex justify-between gap-2.5 flex-wrap [&_p]:text-muted mb-4 items-center
          [.manager-shell_&_p]:text-[.8rem] [.manager-shell_&_p]:text-ink-muted">
          <h2 class="m-0 text-[1.1rem]">Satuan jual dan harga</h2>
          <p class="m-0">{{ product.sale_units.length }} metode tercatat</p>
        </div>
        <p v-if="!product.sale_units.length" class="m-0 empty text-ink-muted">Belum ada satuan jual.</p>
        <div v-else class="table-scroll w-full overflow-x-auto" tabindex="0" role="region" aria-label="Tabel satuan jual dan harga">
          <table class="w-full min-w-[28rem] border-collapse text-left" aria-label="Satuan jual dan harga produk">
            <thead class="bg-canvas-subtle text-ink-muted text-[.8125rem]">
              <tr><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Satuan jual</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Status</th><th scope="col" class="py-3 px-4 border-b border-b-border-subtle align-middle amount text-right tabular-nums whitespace-nowrap">Harga</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Isi per satuan</th></tr>
            </thead>
            <tbody>
              <tr v-for="unit in product.sale_units" :key="unit.id">
                <th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="row">{{ unitName(unit.label) }}</th>
                <td class="py-3 px-4 border-b border-b-border-subtle align-middle"><span class="status-chip inline-flex items-center gap-1.5 py-[.22rem] px-[.6rem] rounded-full bg-surface-hover
                  text-ink-muted text-[.78rem] font-medium leading-[1.5] whitespace-nowrap before:content-[''] before:w-1.5
                  before:h-1.5 before:rounded-full before:bg-current before:flex-none
                  [&[data-tone='active']]:bg-status-active-bg [&[data-tone='active']]:text-status-active
                  [&[data-tone='active']::before]:bg-status-active-bright [&[data-tone='inactive']]:bg-status-inactive-bg
                  [&[data-tone='inactive']]:text-status-inactive [&[data-tone='pending']]:bg-status-pending-bg
                  [&[data-tone='pending']]:text-status-pending" :data-tone="unit.is_active ? 'active' : 'inactive'">{{ activeLabel(unit.is_active) }}</span></td>
                <td class="py-3 px-4 border-b border-b-border-subtle align-middle amount text-right tabular-nums whitespace-nowrap">{{ rupiah(unit.price_idr) }}</td>
                <td class="py-3 px-4 border-b border-b-border-subtle align-middle">1 {{ unitName(unit.label) }} = {{ quantity(unit.stock_factor) }} {{ product.stock_items[0]?.base_unit ?? 'satuan stok' }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
      <section class="panel stack grid gap-3.5 justify-items-start [&>.table-scroll]:w-full [&>.entries]:w-full bg-surface
        border border-border-subtle rounded-2xl p-[clamp(16px,1.6vw,24px)] shadow-card mb-4 wrap-anywhere">
        <div class="section-heading flex justify-between gap-2.5 flex-wrap [&_p]:text-muted mb-4 items-center
          [.manager-shell_&_p]:text-[.8rem] [.manager-shell_&_p]:text-ink-muted">
          <h2 class="m-0 text-[1.1rem]">Riwayat stok</h2>
          <p class="m-0">{{ product.stock_items.length }} identitas stok</p>
        </div>
        <p v-if="!product.stock_items.length" class="m-0 empty text-ink-muted">Belum ada identitas stok.</p>
        <div v-else class="table-scroll w-full overflow-x-auto" tabindex="0" role="region" aria-label="Tabel riwayat stok produk">
          <table class="w-full min-w-[24rem] border-collapse text-left" aria-label="Riwayat stok produk">
            <thead class="bg-canvas-subtle text-ink-muted text-[.8125rem]">
              <tr><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Warna</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Status</th><th scope="col" class="py-3 px-4 border-b border-b-border-subtle align-middle amount text-right tabular-nums whitespace-nowrap">Stok</th></tr>
            </thead>
            <tbody>
              <tr v-for="item in product.stock_items" :key="item.id">
                <th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="row">{{ item.color_name || 'Satuan utama' }}</th>
                <td class="py-3 px-4 border-b border-b-border-subtle align-middle"><span class="status-chip inline-flex items-center gap-1.5 py-[.22rem] px-[.6rem] rounded-full bg-surface-hover
                  text-ink-muted text-[.78rem] font-medium leading-[1.5] whitespace-nowrap before:content-[''] before:w-1.5
                  before:h-1.5 before:rounded-full before:bg-current before:flex-none
                  [&[data-tone='active']]:bg-status-active-bg [&[data-tone='active']]:text-status-active
                  [&[data-tone='active']::before]:bg-status-active-bright [&[data-tone='inactive']]:bg-status-inactive-bg
                  [&[data-tone='inactive']]:text-status-inactive [&[data-tone='pending']]:bg-status-pending-bg
                  [&[data-tone='pending']]:text-status-pending" :data-tone="item.is_active ? 'active' : 'inactive'">{{ activeLabel(item.is_active) }}</span></td>
                <td class="py-3 px-4 border-b border-b-border-subtle align-middle amount text-right tabular-nums whitespace-nowrap">{{ quantity(item.quantity) }} {{ item.base_unit }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </template>
  </main>
</template>

