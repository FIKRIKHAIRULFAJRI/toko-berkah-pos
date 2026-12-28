<script setup>
import { computed, nextTick, ref, watch } from 'vue'
import { Archive, CircleAlert, Pencil, Plus, Search, Trash2 } from '@lucide/vue'
import ProductCreateDialog from '../components/ProductCreateDialog.vue'
import PageFeedback from '../components/PageFeedback.vue'
import SearchEmptyState from '../components/SearchEmptyState.vue'
import { rupiah, unitName } from '../format.js'
import { activeLabel, managerError, useManagerApi, usePages } from '../manager.js'
import { notify } from '../notifications.js'

const { request } = useManagerApi()
const { rows, loading, error, total, page, pageSize, apply, reload, retry, goTo } = usePages(request, '/products')
const query = ref('')
watch(query, (value, previous, onCleanup) => {
  const trimmed = value.trim()
  if (!trimmed) {
    apply({ q: '' })
    return
  }
  const timer = setTimeout(() => apply({ q: trimmed }), 250)
  onCleanup(() => clearTimeout(timer))
})
const creator = ref(null)
const confirmDialog = ref(null)
const selected = ref(null)
const deleting = ref(false)
const deleteError = ref('')
const heading = ref(null)
const archiving = computed(() => selected.value?.delete_mode === 'ARCHIVE')
function priceLabel(product) {
  if (product.kind === 'THREAD') {
    return product.pricing_mode === 'MANUAL' ? 'Harga eceran' : 'Ditimbang'
  }
  if (product.price_from_idr != null && product.price_to_idr != null) {
    return product.price_from_idr === product.price_to_idr
      ? rupiah(product.price_from_idr)
      : `${rupiah(product.price_from_idr)} – ${rupiah(product.price_to_idr)}`
  }
  if (product.sale_unit_price_idr != null) return rupiah(product.sale_unit_price_idr)
  return 'Belum diatur'
}
function stockUnitLabel(product) {
  if (product.base_unit) return product.base_unit
  return product.stock_item_count > 0 ? 'Beragam' : '—'
}
async function refreshList() {
  await reload()
}
async function saved(message, tone = 'success', detail = '') {
  notify(message, tone, { detail })
  await refreshList()
  heading.value?.focus()
}
async function confirmDelete(product) {
  selected.value = product
  deleteError.value = ''
  await nextTick()
  confirmDialog.value.showModal()
}
async function removeProduct() {
  if (deleting.value || !selected.value || selected.value.delete_reason !== '') return
  deleting.value = true
  deleteError.value = ''
  try {
    const result = await request(`/products/${selected.value.id}`, { method: 'DELETE' })
    if (result.archived) {
      notify('Produk diarsipkan', 'success', {
        detail: `${selected.value.name} tidak lagi tampil di Daftar Produk, Stok, dan Kasir. Riwayatnya tetap tersimpan.`,
      })
    } else {
      notify('Produk dihapus permanen', 'success', {
        detail: `${selected.value.name} beserta konfigurasi satuannya telah dihapus.`,
      })
    }
    confirmDialog.value.close()
    selected.value = null
    await refreshList()
    heading.value?.focus()
  } catch (err) {
    deleteError.value = managerError(err)
    if (err.status === 404) {
      confirmDialog.value.close()
      selected.value = null
      notify('Produk sudah tidak ada di daftar', 'info')
      await refreshList()
    } else if (err.status === 409) {
      await refreshList()
    }
  } finally {
    deleting.value = false
  }
}

apply()
</script>

<template>
  <main class="page-width dashboard product-catalog w-[min(calc(100%_-_2rem),72rem)] mx-auto py-[clamp(20px,3vw,36px)]
    @container">
    <div class="dashboard-heading flex justify-between gap-2.5 flex-wrap [&_h1+p]:mt-[.6rem] [&_h1+p]:text-muted mb-5
      items-start [.manager-shell_&_h1+p:not(.status-line)]:mt-1.5
      [.manager-shell_&_h1+p:not(.status-line)]:text-ink-muted
      [.manager-shell_&_h1+p:not(.status-line)]:text-[.86rem] [.manager-shell_&_h1+p:not(.status-line)]:max-w-[75ch]">
      <div>
        <h1 class="m-0 text-[clamp(1.5rem,3vw,2rem)] tracking-[-.035em] leading-[1.15]" ref="heading" tabindex="-1">Daftar Produk</h1>
        <p class="m-0">Kelola produk, harga jual, dan status tampil di kasir</p>
      </div>
      <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary add-toggle min-h-11 border border-primary
        rounded-lg py-2.5 px-4 font-semibold bg-primary text-white
        inline-flex items-center justify-center gap-1.5 max-sm:w-full" aria-haspopup="dialog" @click="creator.open()"><Plus :size="18" aria-hidden="true" />Tambah produk</button>
    </div>
    <ProductCreateDialog ref="creator" :request="request" @saved="saved" />
    <dialog ref="confirmDialog" class="panel m-auto w-[min(30rem,calc(100%_-_2rem))] max-w-none max-h-[calc(100dvh_-_2rem)] overflow-auto
      rounded-[16px] border border-border-subtle bg-surface p-0 font-[inherit] text-ink wrap-anywhere
      shadow-[0_16px_40px_-12px_rgba(23,25,35,0.22)]" aria-labelledby="delete-title" aria-describedby="delete-impact"
      @cancel="deleting && $event.preventDefault()">
      <div class="grid gap-4 p-5 sm:p-6">
        <div class="flex items-start gap-4">
          <span class="grid size-11 flex-none place-items-center rounded-[12px]"
            :class="archiving ? 'bg-surface-selected text-accent' : 'bg-action-red-soft text-action-red'" aria-hidden="true">
            <Archive v-if="archiving" :size="20" :stroke-width="2" />
            <Trash2 v-else :size="20" :stroke-width="2" />
          </span>
          <div class="min-w-0 flex-1">
            <h2 class="m-0 text-balance text-lg font-semibold leading-snug tracking-[-.01em]" id="delete-title">{{ archiving ? 'Arsipkan' : 'Hapus' }} “{{ selected?.name ?? 'produk' }}”?</h2>
            <p class="m-0 mt-2 text-balance text-sm leading-[1.55] text-ink-muted" id="delete-impact">
              <template v-if="archiving">Produk tidak lagi tampil di Daftar Produk, Stok, dan Kasir.</template>
              <template v-else>Produk dan konfigurasi satuannya akan dihapus permanen.</template>
            </p>
          </div>
        </div>
        <p v-if="deleteError" role="alert" class="m-0 flex items-start gap-2.5 rounded-[12px] border border-action-red/25 bg-action-red-soft px-3.5 py-3 text-sm leading-6 text-ink">
          <CircleAlert class="mt-1 size-4 flex-none text-action-red" :stroke-width="2" aria-hidden="true" />
          <span>{{ deleteError }}</span>
        </p>
      </div>
      <div class="flex flex-col gap-2 border-t border-border-subtle bg-surface px-5 py-4 sm:flex-row sm:justify-end sm:px-6">
        <button type="button" class="inline-flex min-h-11 min-w-[5.5rem] cursor-pointer items-center justify-center rounded-lg border border-action-red bg-action-red
          px-4 text-sm font-semibold text-white transition-[filter,box-shadow] duration-150
          hover:not-disabled:brightness-90 active:not-disabled:translate-y-px disabled:cursor-not-allowed disabled:opacity-60
          focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-action-red motion-reduce:transition-none" autofocus :disabled="deleting" @click="confirmDialog.close()">Batal</button>
        <button type="button" class="inline-flex min-h-11 min-w-[5.5rem] cursor-pointer items-center justify-center gap-2 rounded-lg border border-primary bg-primary
          px-4 text-sm font-semibold text-white transition-[filter,box-shadow] duration-150
          active:not-disabled:translate-y-px disabled:cursor-not-allowed disabled:opacity-60
          focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary motion-reduce:transition-none" :disabled="deleting || !selected" :aria-busy="deleting" @click="removeProduct">
          <span v-if="deleting" class="spinner inline-block size-[1em] flex-none animate-spin rounded-full border-2 border-current border-e-transparent [animation-duration:.7s] motion-reduce:animate-none" aria-hidden="true"></span>
          {{ deleting ? (archiving ? 'Mengarsipkan…' : 'Menghapus…') : (archiving ? 'Arsipkan produk' : 'Hapus') }}
        </button>
      </div>
    </dialog>
    <section class="panel stack list-panel grid justify-items-start [&>.table-scroll]:w-full [&>.entries]:w-full bg-surface border
      border-border-subtle rounded-2xl p-[clamp(16px,1.6vw,24px)] shadow-card mb-4 wrap-anywhere gap-4" aria-label="Katalog produk">
      <div class="form-row catalog-filter flex flex-wrap gap-3 [&_label]:grid [&_label]:gap-2 [&_label]:min-w-0
        [&_label]:max-w-full [&_.form-message]:flex-[0_0_100%] [dialog_&:has(>button)]:w-full
        [dialog_&:has(>button)]:justify-end [dialog_&:has(>button)]:gap-2 w-full pb-4 border-b border-b-border-subtle
        items-end [&.catalog-filter_label:first-child]:flex-[0_1_26rem] [&.catalog-filter_label:first-child]:w-full
        [&.catalog-filter_label:first-child]:max-w-full @max-[621px]:[&.catalog-filter>label:first-child]:basis-[100%]" role="search">
        <label class="font-semibold">Cari nama produk <span class="search-field grid items-center relative [&.search-field_svg]:absolute [&.search-field_svg]:left-3
          [&.search-field_svg]:text-ink-muted [&.search-field_svg]:pointer-events-none [&.search-field_input]:w-full
          [&.search-field_input]:pl-9.5"><Search :size="18" aria-hidden="true" /><input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" v-model="query" type="search" maxlength="160" placeholder="Sebagian nama, mis. Jarum"></span></label>
      </div>
      <div v-if="rows.length" class="table-scroll w-full overflow-x-auto" tabindex="0" role="region" aria-label="Tabel daftar produk">
        <table class="w-full border-collapse text-left catalog-table [&.catalog-table_thead_th:last-child]:text-right
          @max-[621px]:block @max-[621px]:[&.catalog-table_tbody_:is(th,td)]:p-0
          @max-[621px]:[&.catalog-table_tbody_:is(th,td)]:border-0
          @max-[621px]:[&.catalog-table_tbody_tr:last-child]:border-b-0" aria-label="Daftar produk">
          <thead class="bg-canvas-subtle text-ink-muted text-[.8125rem] @max-[621px]:absolute @max-[621px]:w-0.25 @max-[621px]:h-0.25
            @max-[621px]:overflow-hidden @max-[621px]:[clip-path:inset(50%)]"><tr><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Produk</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Metode Penjualan</th><th scope="col" class="py-3 px-4 border-b border-b-border-subtle align-middle price-cell @min-[621px]:text-right
            @min-[621px]:tabular-nums @max-[621px]:col-[1] @max-[621px]:row-[3]
            @max-[621px]:[&.price-cell::before]:content-['Harga:_'] @max-[621px]:[&.price-cell::before]:text-ink-muted">Harga</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Satuan Stok</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Status</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Aksi</th></tr></thead>
          <tbody class="@max-[621px]:block">
            <tr class="@max-[621px]:grid @max-[621px]:grid-cols-[minmax(0,1fr)_auto] @max-[621px]:gap-y-1.5 @max-[621px]:gap-x-3
              @max-[621px]:py-3 @max-[621px]:px-0 @max-[621px]:border-b @max-[621px]:border-b-border-subtle" v-for="product in rows" :key="product.id">
               <th class="py-3 px-4 border-b border-b-border-subtle align-middle wrap-anywhere" scope="row">{{ product.name }}</th>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle unit-cell @max-[621px]:col-span-full
                @max-[621px]:row-[2]">
                <span v-if="product.kind === 'THREAD'">{{ product.pricing_mode === 'MANUAL' ? 'Harga eceran' : 'Ditimbang' }}</span>
                <span v-else>{{ product.sale_unit_label ? unitName(product.sale_unit_label) : 'Belum diatur' }}</span>
              </td>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle price-cell @min-[621px]:text-right
                @min-[621px]:tabular-nums @max-[621px]:col-[1] @max-[621px]:row-[3]
                @max-[621px]:[&.price-cell::before]:content-['Harga:_'] @max-[621px]:[&.price-cell::before]:text-ink-muted">{{ priceLabel(product) }}</td>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle stock-unit-cell @max-[621px]:col-[2]
                @max-[621px]:row-[3] @max-[621px]:text-right @max-[621px]:[&.stock-unit-cell::before]:content-['Satuan_stok:_']
                @max-[621px]:[&.stock-unit-cell::before]:text-ink-muted">{{ stockUnitLabel(product) }}</td>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle status-cell @max-[621px]:col-[2] @max-[621px]:row-[1]
                @max-[621px]:justify-self-end"><span class="status-chip inline-flex items-center gap-1.5 py-[.22rem] px-[.6rem] rounded-full bg-surface-hover
                text-ink-muted text-[.78rem] font-medium leading-[1.5] whitespace-nowrap before:content-[''] before:w-1.5
                before:h-1.5 before:rounded-full before:bg-current before:flex-none
                [&[data-tone='active']]:bg-status-active-bg [&[data-tone='active']]:text-status-active
                [&[data-tone='active']::before]:bg-status-active-bright [&[data-tone='inactive']]:bg-status-inactive-bg
                [&[data-tone='inactive']]:text-status-inactive [&[data-tone='pending']]:bg-status-pending-bg
                [&[data-tone='pending']]:text-status-pending" :data-tone="product.is_active ? 'active' : 'inactive'">{{ activeLabel(product.is_active) }}</span></td>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle action-cell text-right @max-[621px]:col-span-full
                @max-[621px]:row-[4] @max-[621px]:text-right">
                <div class="row-actions [.manager-shell_&]:flex [.manager-shell_&]:gap-2 [.manager-shell_&]:justify-end
                  [.manager-shell_&_:is(button,a)]:inline-grid [.manager-shell_&_:is(button,a)]:place-items-center
                  [.manager-shell_&_:is(button,a)]:w-10 [.manager-shell_&_:is(button,a)]:h-10
                  max-sm:[.manager-shell_&_:is(button,a)]:w-11 max-sm:[.manager-shell_&_:is(button,a)]:h-11
                  [.manager-shell_&_:is(button,a)]:p-0 [.manager-shell_&_button.danger]:text-action-red
                  [.manager-shell_&_button.danger:hover:not(:disabled)]:bg-action-red-soft">
                  <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary border border-primary rounded-lg
                    py-2.5 px-4 font-semibold bg-primary text-white" :aria-label="`Edit ${product.name}`" title="Edit produk" @click="creator.open(product.id)"><Pencil :size="18" aria-hidden="true" /></button>
                  <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 danger border rounded-lg py-2.5
                    px-4 font-semibold bg-action-red text-surface border-action-red focus-visible:outline-action-red
                   " :disabled="product.delete_reason !== ''" :aria-label="`Hapus ${product.name}`" :title="(product.delete_reason ?? 'Kelayakan hapus belum tersedia.') || (product.delete_mode === 'ARCHIVE' ? 'Arsipkan produk' : 'Hapus produk')" @click="confirmDelete(product)"><Trash2 :size="18" aria-hidden="true" /></button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <SearchEmptyState v-if="!loading && !error && !rows.length && query.trim()" :query="query.trim()"
        title="Produk tidak ditemukan" hint="Periksa ejaan atau hapus kata kunci untuk melihat semua produk." />
      <PageFeedback :loading="loading" :error="error" :total="total" :page="page" :page-size="pageSize" unit="produk"
        :empty="rows.length || query.trim() ? '' : 'Belum ada produk.'" @retry="retry" @page="goTo" />
    </section>
  </main>
</template>

