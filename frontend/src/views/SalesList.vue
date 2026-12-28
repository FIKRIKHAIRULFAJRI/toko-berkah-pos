<script setup>
import { computed, reactive, ref } from 'vue'
import { ArrowLeftRight, Eye } from '@lucide/vue'
import PageFeedback from '../components/PageFeedback.vue'
import SaleQueueActions from '../components/SaleQueueActions.vue'
import { rupiah } from '../format.js'
import { usePages, useRows } from '../manager.js'
import { notify, refreshBadges } from '../notifications.js'
import { saleMethods, saleStatuses } from '../sales.js'
import { openReceiptFromLink } from '../receiptState.js'
import { session, useSessionApi } from '../session.js'

const props = defineProps({ queue: Boolean })
const { request } = useSessionApi()
const emptyFilters = { method: '', date_from: '', date_to: '' }
const filters = reactive({ ...emptyFilters })
const applied = ref({ ...emptyFilters })
const canAct = computed(() => props.queue && ['CASHIER', 'MANAGER'].includes(session.value?.user?.role))

async function mapSaleRows(rows, options) {
  if (!props.queue) return rows
  return Promise.all(rows.map(async (sale) => {
    const hasNames = Array.isArray(sale.item_names)
    const hasItems = Array.isArray(sale.items)
    if (hasNames && hasItems && 'sender_name' in sale) return sale
    try {
      const detail = await request(`/sales/${encodeURIComponent(sale.id)}`, options)
      return {
        ...sale,
        items: hasItems ? sale.items : (detail.items ?? []),
        item_names: hasNames ? sale.item_names : (detail.items ?? []).map((item) => item.product_name),
        sender_name: 'sender_name' in sale ? sale.sender_name : (detail.payment?.sender_name ?? null),
      }
    } catch {
      return sale
    }
  }))
}

const historyState = usePages(request, '/sales', mapSaleRows)
const queueState = useRows(request, '/sales', mapSaleRows)
const rows = props.queue ? queueState.rows : historyState.rows
const loading = props.queue ? queueState.loading : historyState.loading
const error = props.queue ? queueState.error : historyState.error
const total = props.queue ? ref(0) : historyState.total
const page = props.queue ? ref(1) : historyState.page
const pageSize = props.queue ? ref(10) : historyState.pageSize
const apply = props.queue ? queueState.apply : historyState.apply
const reload = props.queue ? queueState.reload : historyState.reload
const retry = props.queue ? queueState.retry : historyState.retry
const goTo = props.queue ? () => {} : historyState.goTo
const dayFormat = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeZone: 'UTC' })
const dayLabel = value => dayFormat.format(new Date(`${value}T00:00:00Z`))
const filterSummary = computed(() => {
  const { date_from, date_to, method } = applied.value
  const labels = []
  if (date_from) labels.push(`Dari ${dayLabel(date_from)}`)
  if (date_to) labels.push(`sampai ${dayLabel(date_to)}`)
  if (method) labels.push(saleMethods[method])
  return labels.join(', ') || 'Semua transaksi'
})
const formatTime = computed(() => new Intl.DateTimeFormat('id-ID', {
  dateStyle: 'medium', timeStyle: 'short', timeZone: session.value?.timezone ?? 'Asia/Jakarta',
}))

function applyHistory() {
  applied.value = { ...filters }
  apply(applied.value)
}

function productNames(sale) {
  return (sale.item_names ?? []).join(', ') || 'Tidak ada produk'
}

function senderName(sale) {
  return sale.sender_name?.trim() || 'Belum diisi'
}

function handleSaleChanged({ message, tone }) {
  notify(message, tone ?? 'success')
  refreshBadges()
  reload()
}

function reset() {
  Object.assign(filters, emptyFilters)
  applyHistory()
}

apply(props.queue ? { method: 'TRANSFER', status: 'PENDING_CONFIRMATION' } : applied.value)
</script>

<template>
  <main class="page-width dashboard sales-page w-[min(calc(100%_-_2rem),72rem)] mx-auto py-[clamp(20px,3vw,36px)] @container wrap-anywhere
    [&.sales-page_:is(.section-heading,.active-filters,.history-filters,.history-mobile,.panel>.stack)]:w-full" :class="{ history: !queue }">
    <div class="dashboard-heading flex items-start justify-between
      gap-2.5 flex-wrap mb-5 [&_h1+p:not(.status-line)]:mt-1.5
      [&_h1+p:not(.status-line)]:text-ink-muted
      [&_h1+p:not(.status-line)]:text-[.86rem] [&_h1+p:not(.status-line)]:max-w-[75ch]">
      <div>
        <h1 class="m-0 text-[clamp(1.5rem,3vw,2rem)] tracking-[-.035em] leading-[1.15]">{{ queue ? 'Antrean Transfer' : 'Riwayat Transaksi' }}</h1>
        <p class="m-0" v-if="queue">Transfer menunggu konfirmasi dari semua periode, terbaru dahulu.</p>
        <p class="m-0" v-else>Filter tanggal berdasarkan waktu transaksi dibuat, termasuk transaksi yang dibatalkan.</p>
      </div>
    </div>
    <section v-if="!queue" class="panel bg-surface border border-border-subtle rounded-2xl p-[clamp(16px,1.6vw,24px)] shadow-card mb-4 wrap-anywhere" aria-labelledby="history-filter-title">
      <div class="section-heading flex items-center justify-between gap-2.5 flex-wrap [&_p]:text-muted mb-[.75rem]
        [.manager-shell_&]:mb-4 [.manager-shell_&]:items-center [.manager-shell_&_p]:text-[.8rem]
        [.manager-shell_&_p]:text-ink-muted">
        <h2 class="m-0 text-[1.1rem]" id="history-filter-title">Cari transaksi</h2>
      </div>
      <form class="form-row history-filters flex-wrap [&_label]:grid [&_label]:gap-2 [&_label]:min-w-0 [&_label]:max-w-full
        [&_.form-message]:flex-[0_0_100%] [dialog_&:has(>button)]:w-full [dialog_&:has(>button)]:justify-end
        [dialog_&:has(>button)]:gap-2 grid grid-cols-[repeat(3,minmax(0,1fr))_auto] items-end gap-3
        [&.history-filters_:is(input,select)]:w-full [&.history-filters_.sale-field]:min-w-0
        [&.history-filters_.history-filter-actions]:col-auto [&.history-filters_.history-filter-actions]:m-0
        [&.history-filters_.history-filter-actions]:flex-nowrap @max-[681px]:grid-cols-2
        @max-[681px]:[&.history-filters_.history-filter-actions]:col-span-full
        @max-[681px]:[&.history-filters_.history-filter-actions]:justify-end @max-[481px]:grid-cols-1" @submit.prevent="applyHistory">
        <div class="sale-field grid gap-2 min-w-0 max-w-full">
          <label class="font-semibold" for="history-from">Dari tanggal</label>
          <input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" id="history-from" v-model="filters.date_from" type="date" :max="filters.date_to || undefined">
        </div>
        <div class="sale-field grid gap-2 min-w-0 max-w-full">
          <label class="font-semibold" for="history-to">Sampai tanggal</label>
          <input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" id="history-to" v-model="filters.date_to" type="date" :min="filters.date_from || undefined">
        </div>
        <div class="sale-field grid gap-2 min-w-0 max-w-full">
          <label class="font-semibold" for="history-method">Metode</label>
          <select class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" id="history-method" v-model="filters.method">
            <option value="">Semua metode</option>
            <option v-for="(label, code) in saleMethods" :key="code" :value="code">{{ label }}</option>
          </select>
        </div>
        <div class="form-row history-filter-actions flex flex-wrap items-end gap-3 [&_label]:grid [&_label]:gap-2 [&_label]:min-w-0
          [&_label]:max-w-full [&_.form-message]:flex-[0_0_100%] [dialog_&:has(>button)]:w-full
          [dialog_&:has(>button)]:justify-end [dialog_&:has(>button)]:gap-2 @max-[481px]:!grid @max-[481px]:grid-cols-2 @max-[481px]:w-full">
          <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary min-h-11 border border-primary rounded-lg
            py-2.5 px-4 font-semibold bg-primary text-white">Filter</button>
          <button type="button" class="filter-reset min-h-11 cursor-pointer rounded-lg border border-action-red bg-action-red px-4 font-semibold text-white hover:brightness-90" aria-label="Reset filter" @click="reset">Reset</button>
        </div>
      </form>
    </section>
    <section class="panel stack bg-surface border border-border-subtle rounded-2xl p-[clamp(16px,1.6vw,24px)] shadow-card mb-4 wrap-anywhere grid gap-3.5
      justify-items-start [&>.table-scroll]:w-full [&>.entries]:w-full [&.transfer-queue_tbody_th]:whitespace-normal
      [&.transfer-queue_tbody_th]:wrap-anywhere [&.transfer-queue_small]:mt-0.5 [&.transfer-queue_small]:font-normal
      [&.transfer-queue_tbody]:font-normal" :class="{ 'transfer-queue': queue }">
      <template v-if="queue">
        <div class="section-heading queue-heading flex items-center gap-2.5 flex-wrap [&_p]:text-muted mb-[.75rem]
          [.manager-shell_&]:mb-4 [.manager-shell_&]:items-center [.manager-shell_&_p]:text-[.8rem]
          [.manager-shell_&_p]:text-ink-muted justify-between gap-y-2 gap-x-3">
          <div class="heading-with-icon flex items-center flex-wrap gap-2 min-w-0 [&.heading-with-icon_h2]:m-0">
            <span class="icon-tile grid place-items-center w-9 h-9 flex-none rounded-lg bg-surface-selected text-accent
              [&.icon-tile_svg]:w-4.5 [&.icon-tile_svg]:h-4.5"><ArrowLeftRight :size="18" aria-hidden="true" /></span>
            <h2 class="m-0 text-[1.1rem]">Transfer menunggu</h2>
          </div>
        </div>
      </template>
      <template v-else>
        <h2 class="m-0 text-[1.1rem]">Daftar transaksi</h2>
        <p class="active-filters [.manager-shell_&]:text-ink-muted [.manager-shell_&]:text-[.82rem] m-0 text-ink-muted
          text-[.84rem] wrap-anywhere" aria-live="polite"><strong>Filter aktif:</strong> {{ filterSummary }}</p>
        <ul v-if="rows.length" class="history-mobile table-cards-viewport hidden @max-[681px]:block @max-[681px]:list-none @max-[681px]:p-0 @max-[681px]:m-0
          @max-[681px]:w-full @max-[681px]:[&.history-mobile_li]:grid
          @max-[681px]:[&.history-mobile_li]:grid-cols-[minmax(0,1fr)_auto]
          @max-[681px]:[&.history-mobile_li]:items-baseline @max-[681px]:[&.history-mobile_li]:gap-y-1
          @max-[681px]:[&.history-mobile_li]:gap-x-3 @max-[681px]:[&.history-mobile_li]:py-3
          @max-[681px]:[&.history-mobile_li]:border-t @max-[681px]:[&.history-mobile_li]:border-t-border-subtle
          @max-[681px]:[&.history-mobile_li:first-child]:border-t-0
          @max-[681px]:[&.history-mobile_li>:is(time,div)]:col-span-full
          @max-[681px]:[&.history-mobile_li>:is(time,div)]:text-[.84rem]
          @max-[681px]:[&.history-mobile_li>:is(time,div)]:text-ink-muted
          @max-[681px]:[&.history-mobile_.sale-money]:tabular-nums">
          <li v-for="sale in rows" :key="sale.id">
            <strong class="font-semibold text-ink">{{ sale.sale_number }}</strong>
            <strong class="sale-money text-right tabular-nums whitespace-nowrap">{{ rupiah(sale.total_idr) }}</strong>
            <time :datetime="sale.created_at">{{ formatTime.format(new Date(sale.created_at)) }}</time>
            <div>{{ saleMethods[sale.method] }} <span class="sale-status inline-flex items-center gap-1.5 py-[.22rem] px-[.6rem] rounded-full bg-surface-hover
              text-ink-muted text-[.78rem] font-medium leading-[1.5] whitespace-nowrap before:content-[''] before:w-1.5
              before:h-1.5 before:rounded-full before:bg-current before:flex-none
              [&[data-status='SUCCESS']]:bg-status-active-bg [&[data-status='SUCCESS']]:text-status-active
              [&[data-status='SUCCESS']::before]:bg-status-active-bright [&[data-status='CANCELLED']]:bg-status-inactive-bg
              [&[data-status='CANCELLED']]:text-status-inactive [&[data-status='PENDING\_CONFIRMATION']]:bg-status-pending-bg
              [&[data-status='PENDING\_CONFIRMATION']]:text-status-pending" :data-status="sale.status">{{ saleStatuses[sale.status] }}</span></div>
            <div class="col-span-full text-[.86rem] wrap-anywhere"><span class="text-ink-muted">Produk:</span> {{ productNames(sale) }}</div>
            <div class="col-span-full flex justify-end pt-1">
              <a class="inline-grid place-items-center w-10 h-10 max-sm:w-11 max-sm:h-11 p-0 rounded-lg text-accent bg-transparent no-underline
                [&:hover]:bg-surface-selected" :href="`/transaksi/${sale.id}`" :aria-label="`Lihat detail transaksi ${sale.sale_number}`"
                title="Lihat detail transaksi" @click="openReceiptFromLink($event, sale.id)"><Eye :size="18" :stroke-width="2.2" aria-hidden="true" /></a>
            </div>
          </li>
        </ul>
      </template>
      <ul v-if="queue && rows.length" class="transfer-cards table-cards-viewport hidden list-none m-0 p-0 w-full @max-[681px]:block">
        <li v-for="sale in rows" :key="sale.id" class="grid grid-cols-[minmax(0,1fr)_auto] items-baseline gap-y-1 gap-x-3 py-3
          border-t border-t-border-subtle first:border-t-0">
          <strong class="font-semibold text-ink">{{ sale.sale_number }}</strong>
          <span class="text-right font-normal tabular-nums whitespace-nowrap">{{ rupiah(sale.total_idr) }}</span>
          <p class="col-span-full m-0 flex flex-wrap items-center gap-x-2 gap-y-1 text-ink-muted text-[.82rem]"><span class="sale-status inline-flex items-center gap-1.5 py-[.22rem] px-[.6rem] rounded-full bg-surface-hover
            text-ink-muted text-[.78rem] font-medium leading-[1.5] whitespace-nowrap before:content-[''] before:w-1.5
            before:h-1.5 before:rounded-full before:bg-current before:flex-none
            [&[data-status='SUCCESS']]:bg-status-active-bg [&[data-status='SUCCESS']]:text-status-active
            [&[data-status='SUCCESS']::before]:bg-status-active-bright [&[data-status='CANCELLED']]:bg-status-inactive-bg
            [&[data-status='CANCELLED']]:text-status-inactive [&[data-status='PENDING\_CONFIRMATION']]:bg-status-pending-bg
            [&[data-status='PENDING\_CONFIRMATION']]:text-status-pending" :data-status="sale.status">{{ saleStatuses[sale.status] }}</span><span>Dibuat <time :datetime="sale.created_at">{{ formatTime.format(new Date(sale.created_at)) }}</time></span></p>
          <div class="col-span-full text-[.86rem] wrap-anywhere"><span class="text-ink-muted">Nama pengirim:</span> {{ senderName(sale) }}</div>
          <div class="col-span-full text-[.86rem] wrap-anywhere"><span class="text-ink-muted">Produk:</span> {{ productNames(sale) }}</div>
          <div v-if="canAct" class="col-span-full flex justify-end pt-1">
            <SaleQueueActions :sale="sale" @changed="handleSaleChanged" />
          </div>
        </li>
      </ul>
      <div v-if="rows.length" class="table-scroll w-full overflow-x-auto [&.history-table_thead]:bg-canvas-subtle
        [&.history-table_tbody_tr:focus-within]:bg-surface-hover @max-[681px]:[&.history-table]:hidden"
        :class="queue ? '@max-[681px]:hidden' : 'history-table'" tabindex="0" role="region" :aria-label="queue ? 'Tabel antrean Transfer' : 'Tabel riwayat transaksi'">
        <table class="w-full border-collapse text-left transaction-table [&_th]:whitespace-nowrap [&_.sale-status]:whitespace-nowrap
          [&_.sale-money]:tabular-nums [&_.sale-money]:whitespace-nowrap
          [&.transaction-table_thead_th:last-child]:text-right [&.transaction-table_tbody_td:last-child]:text-right">
          <thead class="bg-canvas-subtle text-ink-muted text-[.8125rem]"><tr><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Nomor transaksi</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" v-if="queue" scope="col">Nama pengirim</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle min-w-[12rem]" v-if="queue" scope="col">Produk</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" v-if="queue" scope="col">Status</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle min-w-[12rem]" v-if="!queue" scope="col">Produk</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" v-if="!queue" scope="col">Dibuat</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" v-if="!queue" scope="col">Metode</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" v-if="!queue" scope="col">Status</th><th scope="col" class="py-3 px-4 border-b border-b-border-subtle align-middle sale-money text-right tabular-nums whitespace-nowrap">Total</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle whitespace-nowrap" v-if="!queue || canAct" scope="col">Aksi</th></tr></thead>
          <tbody>
            <tr v-for="sale in rows" :key="sale.id">
              <th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="row">
                 <strong class="font-semibold text-ink">{{ sale.sale_number }}</strong>
                 <small class="block text-muted mt-1" v-if="queue">Dibuat <time :datetime="sale.created_at">{{ formatTime.format(new Date(sale.created_at)) }}</time></small>
              </th>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle whitespace-normal wrap-anywhere" v-if="queue">{{ senderName(sale) }}</td>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle whitespace-normal wrap-anywhere" v-if="queue">{{ productNames(sale) }}</td>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle" v-if="queue"><span class="sale-status inline-flex items-center gap-1.5 py-[.22rem] px-[.6rem] rounded-full bg-surface-hover
                text-ink-muted text-[.78rem] font-medium leading-[1.5] whitespace-nowrap before:content-[''] before:w-1.5
                before:h-1.5 before:rounded-full before:bg-current before:flex-none
                [&[data-status='SUCCESS']]:bg-status-active-bg [&[data-status='SUCCESS']]:text-status-active
                [&[data-status='SUCCESS']::before]:bg-status-active-bright [&[data-status='CANCELLED']]:bg-status-inactive-bg
                [&[data-status='CANCELLED']]:text-status-inactive [&[data-status='PENDING\_CONFIRMATION']]:bg-status-pending-bg
                [&[data-status='PENDING\_CONFIRMATION']]:text-status-pending" :data-status="sale.status">{{ saleStatuses[sale.status] }}</span></td>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle whitespace-normal wrap-anywhere" v-if="!queue">{{ productNames(sale) }}</td>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle" v-if="!queue"><time :datetime="sale.created_at">{{ formatTime.format(new Date(sale.created_at)) }}</time></td>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle" v-if="!queue">{{ saleMethods[sale.method] }}</td>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle" v-if="!queue"><span class="sale-status inline-flex items-center gap-1.5 py-[.22rem] px-[.6rem] rounded-full bg-surface-hover
                text-ink-muted text-[.78rem] font-medium leading-[1.5] whitespace-nowrap before:content-[''] before:w-1.5
                before:h-1.5 before:rounded-full before:bg-current before:flex-none
                [&[data-status='SUCCESS']]:bg-status-active-bg [&[data-status='SUCCESS']]:text-status-active
                [&[data-status='SUCCESS']::before]:bg-status-active-bright [&[data-status='CANCELLED']]:bg-status-inactive-bg
                [&[data-status='CANCELLED']]:text-status-inactive [&[data-status='PENDING\_CONFIRMATION']]:bg-status-pending-bg
                [&[data-status='PENDING\_CONFIRMATION']]:text-status-pending" :data-status="sale.status">{{ saleStatuses[sale.status] }}</span></td>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle sale-money text-right tabular-nums whitespace-nowrap">{{ rupiah(sale.total_idr) }}</td>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle whitespace-nowrap" v-if="!queue || canAct">
                <SaleQueueActions v-if="queue" :sale="sale" @changed="handleSaleChanged" />
                <a v-else class="inline-grid place-items-center w-10 h-10 p-0 rounded-lg text-accent bg-transparent
                  no-underline [&:hover]:bg-surface-selected" :href="`/transaksi/${sale.id}`"
                  :aria-label="`Lihat detail transaksi ${sale.sale_number}`" title="Lihat detail transaksi"
                  @click="openReceiptFromLink($event, sale.id)">
                  <Eye :size="18" :stroke-width="2.2" aria-hidden="true" />
                </a>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <template v-if="queue">
        <p v-if="loading && !rows.length" role="status" class="m-0 text-[.8125rem] text-ink-muted">Memuat antrean Transfer…</p>
        <div v-else-if="error" class="grid w-full justify-items-start gap-3">
          <p class="m-0 error text-action-red" role="alert">{{ error }}</p>
          <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary border rounded-lg py-2.5
            px-4 font-semibold bg-surface text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" type="button" @click="retry">Coba lagi</button>
        </div>
        <p v-else-if="!rows.length" class="m-0 empty text-muted [.manager-shell_&]:text-ink-muted">Tidak ada Transfer yang menunggu konfirmasi.</p>
      </template>
      <PageFeedback v-else :loading="loading" :error="error" :total="total" :page="page" :page-size="pageSize" unit="transaksi"
        :empty="rows.length ? '' : 'Tidak ada transaksi yang cocok. Ubah filter atau pilih Reset untuk melihat semua transaksi.'"
        @retry="retry" @page="goTo" />
    </section>
  </main>
</template>

