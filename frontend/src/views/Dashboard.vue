<script setup>
import { computed, onUnmounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, errorMessage } from '../api.js'
import { consumeFreshPrefetch, getCachedDashboard, setCachedDashboard } from '../dashboardState.js'
import { clearSession, session } from '../session.js'
import RevenueTrend from '../components/RevenueTrend.vue'
import AnimatedNumber from '../components/AnimatedNumber.vue'
import {
  Wallet, ReceiptText, Banknote, Landmark, ChartNoAxesCombined,
  CalendarRange, ArrowLeftRight, PackageX,
} from '@lucide/vue'
import { rupiah } from '../format.js'

const router = useRouter()
const isManager = computed(() => session.value?.user?.role === 'MANAGER')
const timezone = computed(() => session.value?.timezone ?? 'Asia/Jakarta')
const currentUserId = session.value?.user?.id
const dashboard = ref(getCachedDashboard(currentUserId))
const loading = ref(!dashboard.value)
const error = ref('')
let activeRequest

const currency = new Intl.NumberFormat('id-ID')
const dateLabel = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeZone: 'UTC' })
const localDate = (date) => dateLabel.format(new Date(`${date}T00:00:00Z`))
const localInstant = computed(() => new Intl.DateTimeFormat('id-ID', {
  dateStyle: 'medium', timeStyle: 'short', timeZone: timezone.value,
}))
const status = {
  PENDING_CONFIRMATION: 'Menunggu konfirmasi',
  SUCCESS: 'Berhasil',
  CANCELLED: 'Dibatalkan',
}
const methodSummary = (method) => dashboard.value?.summary.by_method.find((entry) => entry.method === method)
  ?? { method, sales_count: 0, revenue_idr: '0' }
const productNames = (sale) => (Array.isArray(sale.item_names) ? sale.item_names.join(', ') : '') || 'Tidak ada produk'
const cashSummary = computed(() => methodSummary('CASH'))
const transferSummary = computed(() => methodSummary('TRANSFER'))

async function goToLogin() {
  clearSession()
  await router.replace('/login')
}

async function load() {
  activeRequest?.abort()
  const controller = new AbortController()
  activeRequest = controller
  loading.value = true
  error.value = ''
  try {
    const data = await api('/dashboard', { signal: controller.signal })
    if (!controller.signal.aborted) {
      dashboard.value = data
      setCachedDashboard(session.value?.user?.id, data)
    }
  } catch (err) {
    if (controller.signal.aborted) return
    if (err.status === 401) await goToLogin()
    else error.value = errorMessage(err)
  } finally {
    if (activeRequest === controller) loading.value = false
  }
}

if (!consumeFreshPrefetch(currentUserId)) load()
onUnmounted(() => activeRequest?.abort())
</script>

<template>
  <main class="page-width dashboard store-dashboard w-[min(calc(100%_-_2rem),72rem)] mx-auto
    [.cashier-shell_&_.badge]:bg-canvas-subtle
    [.cashier-shell_&_.badge]:text-ink-muted [.cashier-shell_&_.badge]:font-medium
    [.cashier-shell_&_.badge]:tabular-nums py-[clamp(20px,3vw,36px)] @container
    tabular-nums" :class="{ 'manager-dashboard': isManager }">
    <div class="dashboard-heading flex items-start justify-between
      gap-2.5 flex-wrap mb-5 [&_h1+p:not(.status-line)]:mt-1.5
      [&_h1+p:not(.status-line)]:text-ink-muted
      [&_h1+p:not(.status-line)]:text-[.86rem] [&_h1+p:not(.status-line)]:max-w-[75ch]
      [&.dashboard-heading>div]:grid [&.dashboard-heading>div]:gap-1.5">
      <div>
        <h1 class="m-0 text-[clamp(1.5rem,3vw,2rem)] tracking-[-.035em] leading-[1.15]">{{ isManager ? 'Beranda Pengelola' : 'Beranda' }}</h1>
        <p v-if="dashboard" class="dashboard-context inline-flex items-center gap-1.5 m-0 text-ink-muted text-[.82rem]
          [&.dashboard-context_svg]:flex-none">
          <CalendarRange class="text-accent" :size="15" aria-hidden="true" />
          <span>
            {{ localDate(dashboard.summary.period.date_from) }}
            <template v-if="dashboard.summary.period.date_to !== dashboard.summary.period.date_from">
              – {{ localDate(dashboard.summary.period.date_to) }}
            </template>
            · {{ dashboard.summary.period.timezone }}
          </span>
        </p>
      </div>
      <RouterLink v-if="isManager" class="primary report-link border border-primary rounded-lg min-h-11 py-2.5 px-4 font-semibold bg-primary
        text-white inline-flex items-center justify-center gap-2 no-underline max-sm:w-full" to="/laporan">
        <ChartNoAxesCombined :size="18" aria-hidden="true" />Lihat laporan
      </RouterLink>
    </div>
    <div v-if="error" class="notice bg-white border border-border rounded-xl p-4 wrap-anywhere mb-4 [&_button]:mt-[.5rem]
      [.manager-shell_&]:bg-surface [.manager-shell_&]:border [.manager-shell_&]:border-border-subtle
      [.manager-shell_&]:rounded-2xl [.manager-shell_&]:p-[clamp(16px,1.6vw,24px)] [.manager-shell_&]:shadow-card
      [.manager-shell_&]:mb-4 [.manager-shell_&]:wrap-anywhere" role="alert">
      <p class="m-0 error text-action-red">{{ error }}</p>
      <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary border rounded-lg py-2.5
        px-4 font-semibold bg-surface text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" @click="load()">Coba lagi</button>
    </div>
    <div v-if="dashboard" :aria-busy="loading">
      <section aria-labelledby="summary-title">
        <div class="section-heading flex items-center justify-between gap-2.5 flex-wrap [&_p]:text-ink-muted [&_p]:text-[.8rem] mb-4">
          <h2 class="m-0 text-[1.1rem]" id="summary-title">Ringkasan penjualan</h2>
        </div>
        <dl class="m-0 metrics grid max-[44rem]:grid-cols-2 grid-cols-2 gap-3 sm:gap-4 mb-5 @min-[660px]:grid-cols-4
          @max-[420px]:grid-cols-1">
          <div class="metric grid content-start gap-2 p-[clamp(14px,1.6vw,24px)] border border-border-subtle rounded-2xl
            bg-surface shadow-card break-words">
            <dt class="flex items-center gap-2.5 m-0 text-ink-muted text-[.82rem] font-medium">
              <span class="metric-icon grid place-items-center w-9 h-9 flex-none rounded-lg bg-surface-selected text-accent"><Wallet :size="18" aria-hidden="true" /></span>
              Omzet total
            </dt>
            <dd class="m-0 text-[clamp(1.35rem,2.4vw,1.85rem)] font-semibold tracking-[-.03em] leading-[1.2]"><AnimatedNumber :value="dashboard.summary.revenue_idr" format="rupiah" /></dd>
            <p class="metric-meta m-0 text-ink-muted text-[.78rem]">Tunai + Transfer</p>
          </div>
          <div class="metric grid content-start gap-2 p-[clamp(14px,1.6vw,24px)] border border-border-subtle rounded-2xl
            bg-surface shadow-card break-words">
            <dt class="flex items-center gap-2.5 m-0 text-ink-muted text-[.82rem] font-medium">
              <span class="metric-icon grid place-items-center w-9 h-9 flex-none rounded-lg bg-surface-selected text-accent"><ReceiptText :size="18" aria-hidden="true" /></span>
              Transaksi berhasil
            </dt>
            <dd class="m-0 text-[clamp(1.35rem,2.4vw,1.85rem)] font-semibold tracking-[-.03em] leading-[1.2]"><AnimatedNumber :value="dashboard.summary.sales_count" /></dd>
            <p class="metric-meta m-0 text-ink-muted text-[.78rem]">{{ currency.format(cashSummary.sales_count) }} tunai · {{ currency.format(transferSummary.sales_count) }} transfer</p>
          </div>
          <div v-for="entry in dashboard.summary.by_method" :key="entry.method" class="metric grid content-start gap-2 p-[clamp(14px,1.6vw,24px)] border border-border-subtle rounded-2xl
            bg-surface shadow-card break-words">
            <dt class="flex items-center gap-2.5 m-0 text-ink-muted text-[.82rem] font-medium">
              <span class="metric-icon grid place-items-center w-9 h-9 flex-none rounded-lg bg-surface-selected text-accent">
                <component :is="entry.method === 'CASH' ? Banknote : Landmark" :size="18" aria-hidden="true" />
              </span>
              Omzet {{ entry.method === 'CASH' ? 'Tunai' : 'Transfer' }}
            </dt>
            <dd class="m-0 text-[clamp(1.35rem,2.4vw,1.85rem)] font-semibold tracking-[-.03em] leading-[1.2]"><AnimatedNumber :value="entry.revenue_idr" format="rupiah" /></dd>
            <p class="metric-meta m-0 text-ink-muted text-[.78rem]">{{ currency.format(entry.sales_count) }} transaksi</p>
          </div>
        </dl>
      </section>

      <div class="operations grid gap-4 mb-4 items-start [&.operations_.panel]:m-0 [&.operations_.panel]:min-w-0
        @min-[740px]:[&.manager-operations]:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]
        @min-[740px]:[&.manager-operations_.worklists]:grid-cols-1" :class="{ 'manager-operations': isManager }">
        <RevenueTrend v-if="isManager" :entries="dashboard.trend ?? []" />
        <div class="worklists grid gap-4 @min-[660px]:grid-cols-2 @max-[421px]:[&.worklists_.entries_li]:items-start">
          <section class="panel worklist bg-surface border border-border-subtle rounded-2xl p-[clamp(16px,1.6vw,24px)] shadow-card mb-4 wrap-anywhere [&.panel.recent-panel]:mb-0" aria-labelledby="pending-title">
            <div class="section-heading worklist-heading flex items-center justify-between gap-2.5 flex-wrap [&_p]:text-muted
              mb-[.75rem] [.manager-shell_&]:mb-4 [.manager-shell_&]:items-center [.manager-shell_&_p]:text-[.8rem]
              [.manager-shell_&_p]:text-ink-muted [&.worklist-heading.section-heading]:gap-y-2
              [&.worklist-heading.section-heading]:gap-x-3 [&.worklist-heading.section-heading]:mb-3">
              <div class="heading-with-icon flex items-center flex-wrap gap-2 min-w-0">
                <span class="icon-tile grid place-items-center w-9 h-9 flex-none rounded-lg bg-surface-selected text-accent
                  [&.icon-tile_svg]:w-4.5 [&.icon-tile_svg]:h-4.5"><ArrowLeftRight :size="18" aria-hidden="true" /></span>
                <h2 class="m-0 text-[1.1rem]" id="pending-title">Transfer menunggu</h2>
                <span class="badge bg-surface-selected rounded-2xl py-[.2rem] px-[.65rem] font-semibold [.manager-shell_&]:inline-flex
                  [.manager-shell_&]:items-center [.manager-shell_&]:justify-center [.manager-shell_&]:min-w-[1.5rem]
                  [.manager-shell_&]:py-0.5 [.manager-shell_&]:px-2 [.manager-shell_&]:rounded-lg
                  [.manager-shell_&]:bg-canvas-subtle [.manager-shell_&]:text-ink-muted [.manager-shell_&]:text-[.75rem]
                  [.manager-shell_&]:font-medium [.manager-shell_&]:tabular-nums [.manager-shell_&]:leading-[1.4]">{{ dashboard.pending_transfers.count }}</span>
              </div>
              <RouterLink class="text-[.82rem] font-medium text-accent underline-offset-3 whitespace-nowrap" to="/transaksi/transfer">Lihat semua</RouterLink>
            </div>
            <p v-if="!dashboard.pending_transfers.items.length" class="m-0 empty text-muted [.manager-shell_&]:text-ink-muted">Tidak ada Transfer yang menunggu konfirmasi.</p>
            <ul v-else class="m-0 list-none p-0 text-[.84rem]">
              <li v-for="sale in dashboard.pending_transfers.items" :key="sale.id"
                class="grid grid-cols-[auto_minmax(0,1fr)_auto] items-baseline gap-x-2 gap-y-1 py-2 not-first:border-t not-first:border-border">
                <strong class="whitespace-nowrap font-semibold text-ink">{{ sale.sale_number }}</strong>
                <span class="min-w-0 truncate font-normal text-ink" :title="productNames(sale)">{{ productNames(sale) }}</span>
                <span class="whitespace-nowrap text-right font-normal tabular-nums">{{ rupiah(sale.total_idr) }}</span>
                <small class="col-span-full text-muted"><time :datetime="sale.created_at">{{ localInstant.format(new Date(sale.created_at)) }}</time></small>
              </li>
            </ul>
          </section>
          <section class="panel worklist bg-surface border border-border-subtle rounded-2xl p-[clamp(16px,1.6vw,24px)] shadow-card mb-4 wrap-anywhere [&.panel.recent-panel]:mb-0" aria-labelledby="stock-title">
            <div class="section-heading worklist-heading flex items-center justify-between gap-2.5 flex-wrap [&_p]:text-muted
              mb-[.75rem] [.manager-shell_&]:mb-4 [.manager-shell_&]:items-center [.manager-shell_&_p]:text-[.8rem]
              [.manager-shell_&_p]:text-ink-muted [&.worklist-heading.section-heading]:gap-y-2
              [&.worklist-heading.section-heading]:gap-x-3 [&.worklist-heading.section-heading]:mb-3">
              <div class="heading-with-icon flex items-center flex-wrap gap-2 min-w-0">
                <span class="icon-tile grid place-items-center w-9 h-9 flex-none rounded-lg bg-surface-selected text-accent
                  [&.icon-tile_svg]:w-4.5 [&.icon-tile_svg]:h-4.5"><PackageX :size="18" aria-hidden="true" /></span>
                <h2 class="m-0 text-[1.1rem]" id="stock-title">Stok habis</h2>
                <span class="badge bg-surface-selected rounded-2xl py-[.2rem] px-[.65rem] font-semibold [.manager-shell_&]:inline-flex
                  [.manager-shell_&]:items-center [.manager-shell_&]:justify-center [.manager-shell_&]:min-w-[1.5rem]
                  [.manager-shell_&]:py-0.5 [.manager-shell_&]:px-2 [.manager-shell_&]:rounded-lg
                  [.manager-shell_&]:bg-canvas-subtle [.manager-shell_&]:text-ink-muted [.manager-shell_&]:text-[.75rem]
                  [.manager-shell_&]:font-medium [.manager-shell_&]:tabular-nums [.manager-shell_&]:leading-[1.4]">{{ dashboard.out_of_stock.count }}</span>
              </div>
              <RouterLink v-if="isManager" class="text-[.82rem] font-medium text-accent underline-offset-3 whitespace-nowrap" to="/stok">Kelola stok</RouterLink>
            </div>
            <p v-if="!dashboard.out_of_stock.items.length" class="m-0 empty text-muted [.manager-shell_&]:text-ink-muted">Tidak ada stok aktif yang habis.</p>
            <ul v-else class="entries worklist-entries list-none m-0 p-0 [&_li]:py-[.55rem] [&_li+li]:border-t [&_li+li]:border-t-border
              [&_li]:flex [&_li]:items-center [&_li]:justify-between [&_li]:gap-[.8rem] [&>.cash-entry]:grid
              [&>.cash-entry]:justify-items-start text-[.84rem] [&.worklist-entries_li]:items-center
              [&.worklist-entries_small]:mt-0.25 [&.worklist-entries_strong]:tabular-nums
              [&.worklist-entries_strong]:whitespace-nowrap
              @max-[421px]:[&.worklist-entries_li]:flex-wrap">
              <li v-for="item in dashboard.out_of_stock.items" :key="item.id">
                <span class="text-ink">
                  <strong>{{ item.product_name }}<template v-if="item.color_name"> · {{ item.color_name }}</template></strong>
                </span>
                <strong class="stock-zero text-ink-muted font-medium">0 {{ item.base_unit }}</strong>
              </li>
            </ul>
          </section>
        </div>
      </div>

      <section class="panel recent-panel bg-surface border border-border-subtle rounded-2xl p-[clamp(16px,1.6vw,24px)] shadow-card mb-4 wrap-anywhere [&.panel.recent-panel]:mb-0" aria-labelledby="recent-title">
        <div class="section-heading flex items-center justify-between gap-2.5 flex-wrap [&_p]:text-muted mb-[.75rem]
          [.manager-shell_&]:mb-4 [.manager-shell_&]:items-center [.manager-shell_&_p]:text-[.8rem]
          [.manager-shell_&_p]:text-ink-muted">
          <h2 class="m-0 text-[1.1rem]" id="recent-title">Transaksi terbaru</h2>
        </div>
        <p v-if="!dashboard.recent_sales.length" class="m-0 empty text-muted [.manager-shell_&]:text-ink-muted">Belum ada transaksi.</p>
        <div v-else class="recent-table table-scroll w-full overflow-x-auto text-[.85rem] [&.recent-table_th:last-child]:text-right
          [&.recent-table_th:last-child]:whitespace-nowrap [&.recent-table_td:last-child]:text-right
          [&.recent-table_td:last-child]:whitespace-nowrap @max-[651px]:hidden"
          tabindex="0" role="region" aria-labelledby="recent-title">
          <table class="w-full border-collapse text-left" aria-labelledby="recent-title">
            <thead class="bg-canvas-subtle text-ink-muted text-[.8125rem]">
              <tr>
                <th class="py-3 px-4 border-b border-b-border-subtle align-middle whitespace-nowrap" scope="col">Nomor transaksi</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle min-w-[12rem]" scope="col">Produk</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle whitespace-nowrap" scope="col">Waktu</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle whitespace-nowrap" scope="col">Metode</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle whitespace-nowrap" scope="col">Status</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle whitespace-nowrap" scope="col">Total</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="sale in dashboard.recent_sales" :key="sale.id">
                <th class="py-3 px-4 border-b border-b-border-subtle align-middle whitespace-nowrap" scope="row">
                  <strong class="font-semibold text-ink">{{ sale.sale_number }}</strong>
                </th>
                <td class="py-3 px-4 border-b border-b-border-subtle align-middle whitespace-normal wrap-anywhere">{{ productNames(sale) }}</td>
                <td class="py-3 px-4 border-b border-b-border-subtle align-middle"><time :datetime="sale.created_at">{{ localInstant.format(new Date(sale.created_at)) }}</time></td>
                <td class="py-3 px-4 border-b border-b-border-subtle align-middle">{{ sale.method === 'CASH' ? 'Tunai' : 'Transfer' }}</td>
                <td class="py-3 px-4 border-b border-b-border-subtle align-middle"><span class="sale-status inline-flex items-center gap-1.5 py-[.22rem] px-[.6rem] rounded-full bg-surface-hover
                  text-ink-muted text-[.78rem] font-medium leading-[1.5] whitespace-nowrap before:content-[''] before:w-1.5
                  before:h-1.5 before:rounded-full before:bg-current before:flex-none
                  [&[data-status='SUCCESS']]:bg-status-active-bg [&[data-status='SUCCESS']]:text-status-active
                  [&[data-status='SUCCESS']::before]:bg-status-active-bright [&[data-status='CANCELLED']]:bg-status-inactive-bg
                  [&[data-status='CANCELLED']]:text-status-inactive [&[data-status='PENDING\_CONFIRMATION']]:bg-status-pending-bg
                  [&[data-status='PENDING\_CONFIRMATION']]:text-status-pending" :data-status="sale.status">{{ status[sale.status] }}</span></td>
                <td class="py-3 px-4 border-b border-b-border-subtle align-middle recent-total">{{ rupiah(sale.total_idr) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <ul v-if="dashboard.recent_sales.length" class="recent-compact table-cards-viewport entries list-none m-0 p-0 [&_li]:py-2.5 [&_li+li]:border-t [&_li+li]:border-t-border [&_li]:flex
          [&_li]:items-center [&_li]:justify-between [&_li]:gap-[.8rem] [&>.cash-entry]:grid
          [&>.cash-entry]:justify-items-start [&.recent-compact]:hidden [&.recent-compact_li]:flex
          [&.recent-compact_li]:items-start [&.recent-compact_li]:justify-between [&.recent-compact_li]:gap-3
          [&.recent-compact_strong]:whitespace-nowrap @max-[651px]:[&.recent-compact]:block">
          <li v-for="sale in dashboard.recent_sales" :key="sale.id">
            <div class="recent-compact-main grid gap-0.5 min-w-0 [&.recent-compact-main_a]:underline-offset-3">
              <strong class="font-semibold text-ink">{{ sale.sale_number }}</strong>
              <span class="text-[.84rem] text-ink wrap-anywhere">{{ productNames(sale) }}</span>
              <small class="block text-muted mt-[.1rem]">
                <time :datetime="sale.created_at">{{ localInstant.format(new Date(sale.created_at)) }}</time>
                · {{ sale.method === 'CASH' ? 'Tunai' : 'Transfer' }}
              </small>
            </div>
            <div class="recent-compact-side grid justify-items-end gap-1 flex-none">
              <strong>{{ rupiah(sale.total_idr) }}</strong>
              <span class="sale-status inline-flex items-center gap-1.5 py-[.22rem] px-[.6rem] rounded-full bg-surface-hover
                text-ink-muted text-[.78rem] font-medium leading-[1.5] whitespace-nowrap before:content-[''] before:w-1.5
                before:h-1.5 before:rounded-full before:bg-current before:flex-none
                [&[data-status='SUCCESS']]:bg-status-active-bg [&[data-status='SUCCESS']]:text-status-active
                [&[data-status='SUCCESS']::before]:bg-status-active-bright [&[data-status='CANCELLED']]:bg-status-inactive-bg
                [&[data-status='CANCELLED']]:text-status-inactive [&[data-status='PENDING\_CONFIRMATION']]:bg-status-pending-bg
                [&[data-status='PENDING\_CONFIRMATION']]:text-status-pending" :data-status="sale.status">{{ status[sale.status] }}</span>
            </div>
          </li>
        </ul>
      </section>
    </div>
  </main>
</template>
