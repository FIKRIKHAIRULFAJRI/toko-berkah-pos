<script setup>
import { computed, nextTick, onScopeDispose, reactive, ref, watch } from 'vue'
import { Banknote, Download, Landmark, ReceiptText, Wallet } from '@lucide/vue'
import { errorMessage } from '../api.js'
import { getCachedDashboard } from '../dashboardState.js'
import AnimatedNumber from '../components/AnimatedNumber.vue'
import ReportTable from '../components/ReportTable.vue'
import { quantity, rupiah } from '../format.js'
import { saleMethods } from '../sales.js'
import { session, useSessionApi } from '../session.js'

const { request } = useSessionApi()
const timezone = computed(() => session.value?.timezone ?? 'Asia/Jakarta')
const base = '/reports/sales'
const xlsx = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'
const tabs = [
  { key: 'transactions', label: 'Transaksi', note: 'Periode mengikuti tanggal konfirmasi pembayaran. Hanya transaksi Berhasil yang dihitung.' },
  { key: 'products', label: 'Rekap Produk', note: 'Periode mengikuti tanggal konfirmasi. Jumlah barang dan berat benang dikelompokkan per satuan jual.' },
]
const activeTab = ref(tabs[0].key)
const tablist = ref(null)
const summary = ref(null)
const summaryLoading = ref(false)
const summaryError = ref('')
const filterError = ref('')
const exporting = ref(false)
const exportError = ref('')
const exportNotice = ref('')
let summaryRequest
let exportRequest

function defaults() {
  const today = new Intl.DateTimeFormat('sv-SE', {
    year: 'numeric', month: '2-digit', day: '2-digit', timeZone: timezone.value,
  }).format(new Date())
  return { date_from: today, date_to: today, method: '' }
}

const draft = reactive(defaults())
const applied = ref({ ...draft })
const summaryStorageKey = (filters) => `pos:report-summary:${session.value?.user?.id ?? ''}:${filters.date_from}:${filters.date_to}:${filters.method}`

function readInitialSummary(filters) {
  try {
    const raw = sessionStorage.getItem(summaryStorageKey(filters))
    if (raw) {
      const parsed = JSON.parse(raw)
      if (parsed && typeof parsed === 'object' && Array.isArray(parsed.by_method)) return parsed
    }
  } catch {
    // Ignore storage read errors.
  }
  const dashSummary = getCachedDashboard(session.value?.user?.id)?.summary
  if (dashSummary && !filters.method && dashSummary.period?.date_from === filters.date_from && dashSummary.period?.date_to === filters.date_to) {
    return dashSummary
  }
  return null
}

summary.value = readInitialSummary(applied.value)
const dayFormat = new Intl.DateTimeFormat('id-ID', { dateStyle: 'long', timeZone: 'UTC' })
const period = computed(() => {
  const from = dayFormat.format(new Date(`${applied.value.date_from}T00:00:00Z`))
  if (applied.value.date_from === applied.value.date_to) return from
  const to = dayFormat.format(new Date(`${applied.value.date_to}T00:00:00Z`))
  return `${from} – ${to}`
})
const query = (filters) => new URLSearchParams(Object.entries(filters).filter(([, value]) => value !== ''))
const dirty = computed(() => draft.date_from !== applied.value.date_from
    || draft.date_to !== applied.value.date_to
    || draft.method !== applied.value.method)

function applyFilters() {
  if (!draft.date_from || !draft.date_to || draft.date_to < draft.date_from) {
    filterError.value = 'Pilih rentang tanggal yang valid.'
    return
  }
  filterError.value = ''
  exportError.value = ''
  exportNotice.value = ''
  applied.value = { ...draft }
}

function resetFilters() {
  Object.assign(draft, defaults())
  applyFilters()
}

async function loadSummary(filters = applied.value) {
  summaryRequest?.abort()
  const controller = new AbortController()
  summaryRequest = controller
  const cached = readInitialSummary(filters)
  if (cached) summary.value = cached
  summaryLoading.value = !summary.value
  summaryError.value = ''
  try {
    const result = await request(`${base}/summary?${query(filters)}`, { signal: controller.signal })
    if (!controller.signal.aborted) {
      summary.value = result
      try {
        sessionStorage.setItem(summaryStorageKey(filters), JSON.stringify(result))
      } catch {
        // Ignore storage quota errors.
      }
    }
  } catch (err) {
    if (!controller.signal.aborted) {
      if (!cached) summary.value = null
      summaryError.value = errorMessage(err)
    }
  } finally {
    if (summaryRequest === controller) summaryLoading.value = false
  }
}

async function navigateTabs(event, index) {
  const next = {
    ArrowLeft: (index + tabs.length - 1) % tabs.length,
    ArrowRight: (index + 1) % tabs.length,
    Home: 0,
    End: tabs.length - 1,
  }[event.key]
  if (next === undefined) return
  event.preventDefault()
  activeTab.value = tabs[next].key
  await nextTick()
  tablist.value?.querySelectorAll('button')[next]?.focus()
}

async function exportWorkbook() {
  if (exporting.value) return
  const filters = applied.value
  const controller = new AbortController()
  exportRequest = controller
  exporting.value = true
  exportNotice.value = ''
  exportError.value = ''
  try {
    const { blob, disposition } = await request(`${base}/export?${query(filters)}`, { download: xlsx, signal: controller.signal })
    if (controller.signal.aborted) return
    const filename = disposition?.match(/\bfilename="([^"]+)"/i)?.[1]
      ?? `Laporan_Penjualan_${filters.date_from}_${filters.date_to}.xlsx`
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = filename
    document.body.append(link)
    link.click()
    link.remove()
    window.setTimeout(() => URL.revokeObjectURL(url), 1000)
    exportNotice.value = `Unduhan dimulai: ${filename}`
  } catch (err) {
    if (!controller.signal.aborted) exportError.value = `Gagal mengunduh Excel. ${errorMessage(err)}`
  } finally {
    exporting.value = false
  }
}

watch(applied, loadSummary, { immediate: true })
onScopeDispose(() => {
  summaryRequest?.abort()
  exportRequest?.abort()
})
</script>

<template>
  <main class="page-width dashboard report-content w-[min(calc(100%_-_2rem),72rem)] mx-auto py-[clamp(20px,3vw,36px)] grid
    grid-cols-1 gap-5 [&_:is(h1,h2,h3,strong)]:font-semibold">
    <div class="report-heading flex flex-wrap items-start justify-between gap-3">
      <div class="flex-[1_1_20rem]">
        <h1 class="m-0 text-[clamp(1.5rem,3vw,2rem)] tracking-[-.035em] leading-[1.15]">Laporan Penjualan</h1>
        <p class="m-0 mt-1.5 text-ink-muted text-[.86rem] max-w-[75ch]" id="export-scope">Excel memuat satu lembar lengkap sesuai filter aktif: Ringkasan Omzet dan Rincian Penjualan.</p>
      </div>
      <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary report-export [&.is-busy]:cursor-wait
        border border-primary rounded-lg py-2.5 px-4 font-semibold bg-primary text-white
        inline-flex items-center justify-center gap-2
        no-underline max-[641px]:w-full" type="button" :disabled="exporting"
        :aria-describedby="`report-applied export-scope${dirty ? ' report-dirty' : ''}`" :class="{ 'is-busy': exporting }" @click="exportWorkbook">
        <span v-if="exporting" class="spinner inline-block w-[1em] h-[1em] me-[.4rem] align-[-.12em] border-[2px] border-current border-e-transparent
          rounded-full animate-spin [animation-duration:.7s] motion-reduce:animate-none
          motion-reduce:border-e-transparent" aria-hidden="true"></span>
        <Download v-else :size="18" aria-hidden="true" />
        {{ exporting ? 'Menyiapkan Excel…' : 'Unduh Excel' }}
      </button>
      <p v-if="exportNotice" class="report-message basis-[100%] wrap-anywhere m-0" role="status">{{ exportNotice }}</p>
      <p v-if="exportError" class="report-message error text-action-red basis-[100%] wrap-anywhere m-0" role="alert">{{ exportError }}</p>
    </div>

    <section class="report-card bg-surface border border-border-subtle rounded-2xl p-[clamp(16px,1.6vw,24px)] min-w-0
      shadow-card" aria-labelledby="report-filters-heading">
      <h2 class="m-0 text-[1.1rem] mb-3" id="report-filters-heading">Periode dan filter laporan</h2>
      <form class="report-filter grid grid-cols-[repeat(3,minmax(0,1fr))_auto] items-end gap-3 my-3 [&_:is(input,select)]:w-full
        [&_:is(input,select)]:max-w-full max-[721px]:grid-cols-2 max-[481px]:grid-cols-1" @submit.prevent="applyFilters">
        <div class="sale-field grid gap-2 min-w-0 max-w-full">
          <label class="font-semibold" for="report-date-from">Dari tanggal</label>
          <input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" id="report-date-from" v-model="draft.date_from" type="date" required :max="draft.date_to || undefined">
        </div>
        <div class="sale-field grid gap-2 min-w-0 max-w-full">
          <label class="font-semibold" for="report-date-to">Sampai tanggal</label>
          <input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" id="report-date-to" v-model="draft.date_to" type="date" required :min="draft.date_from || undefined">
        </div>
        <div class="sale-field grid gap-2 min-w-0 max-w-full">
          <label class="font-semibold" for="report-method">Metode</label>
          <select class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" id="report-method" v-model="draft.method">
            <option value="">Semua metode</option>
            <option v-for="(label, code) in saleMethods" :key="code" :value="code">{{ label }}</option>
          </select>
        </div>
        <div class="form-row report-filter-actions flex items-end gap-3 [&_label]:grid [&_label]:gap-2 [&_label]:min-w-0
          [&_label]:max-w-full [&_.form-message]:flex-[0_0_100%] [dialog_&:has(>button)]:w-full
          [dialog_&:has(>button)]:justify-end [dialog_&:has(>button)]:gap-2 col-auto m-0 flex-nowrap
          max-[721px]:col-span-full max-[721px]:justify-end max-[481px]:grid max-[481px]:grid-cols-2 max-[481px]:w-full">
          <button type="submit" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary min-h-11 border border-primary rounded-lg
            py-2.5 px-4 font-semibold bg-primary text-white">Filter</button>
          <button type="button" class="filter-reset min-h-11 cursor-pointer rounded-lg border border-action-red bg-action-red px-4 font-semibold text-white hover:brightness-90" aria-label="Reset filter" @click="resetFilters">Reset</button>
        </div>
        <p v-if="filterError" class="m-0 form-message error text-action-red col-span-full" role="alert">{{ filterError }}</p>
      </form>
      <div class="report-applied-row grid gap-3 p-4 bg-canvas-subtle border border-border-subtle rounded-xl
        [&+.report-message]:mt-2.5">
        <div id="report-applied" class="report-applied text-ink-muted text-[.85rem] wrap-anywhere" aria-live="polite">
          <h3 class="m-0 text-[.82rem] font-medium text-ink-muted">Filter aktif</h3>
          <p class="m-0 active-period mt-0.5 text-[clamp(1.05rem,2vw,1.3rem)] font-semibold tracking-[-.01em] text-ink">{{ period }}</p>
          <p class="m-0">{{ timezone }} · {{ saleMethods[applied.method] ?? 'Semua metode' }}</p>
        </div>
        <p v-if="dirty" id="report-dirty" class="report-dirty m-0 bg-status-pending-bg border
          border-[color-mix(in_srgb,var(--color-status-pending)_22%,var(--color-surface))] rounded-lg py-2 px-3
          text-[.85rem] text-status-pending" role="status">Perubahan belum diterapkan. Tekan <strong>Filter</strong> untuk memperbarui laporan dan ekspor.</p>
      </div>
    </section>

    <section class="report-summary grid gap-2.5" aria-labelledby="report-summary-heading">
      <h2 class="text-[1.1rem] m-0" id="report-summary-heading">Ringkasan penjualan</h2>
      <p class="report-muted text-ink-muted max-w-[75ch] m-0 text-[.84rem]">Berdasarkan tanggal konfirmasi pembayaran. Hanya transaksi Berhasil yang dihitung.</p>
      <p v-if="summaryLoading && !summary" class="report-message wrap-anywhere m-0" role="status">Memuat ringkasan…</p>
      <div v-if="summaryError" class="report-card stack grid gap-3.5 justify-items-start [&>.table-scroll]:w-full [&>.entries]:w-full bg-surface
        border border-border-subtle rounded-2xl p-[clamp(16px,1.6vw,24px)] min-w-0 shadow-card [&>h2]:mb-3">
        <p class="m-0 error text-action-red" role="alert">{{ summaryError }}</p>
        <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary border rounded-lg py-2.5
          px-4 font-semibold bg-surface text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" type="button" @click="loadSummary()">Coba lagi</button>
      </div>
      <dl v-if="summary" class="m-0 report-kpis grid grid-cols-[repeat(auto-fit,minmax(min(100%,11rem),1fr))] gap-4 mt-1">
        <div class="report-kpi grid gap-2.5 content-start bg-surface border border-border-subtle rounded-2xl
          p-[clamp(16px,1.6vw,22px)] min-w-0 shadow-card wrap-anywhere [&_dd_small]:mt-1.5 [&_dd_small]:text-[.78rem]
          [&_dd_small]:font-medium [&_dd_small]:text-ink-muted">
          <dt class="flex items-center gap-2.5 text-[.82rem] font-medium text-ink-muted"><span class="report-kpi-icon grid place-items-center w-9.5 h-9.5 flex-none rounded-lg bg-surface-selected text-accent"><Wallet :size="18" aria-hidden="true" /></span>Omzet total</dt>
          <dd class="m-0 text-[clamp(1.35rem,2.4vw,1.85rem)] font-semibold tracking-[-.03em] leading-[1.2] tabular-nums"><AnimatedNumber :value="summary.revenue_idr" format="rupiah" /></dd>
        </div>
        <div class="report-kpi grid gap-2.5 content-start bg-surface border border-border-subtle rounded-2xl
          p-[clamp(16px,1.6vw,22px)] min-w-0 shadow-card wrap-anywhere [&_dd_small]:mt-1.5 [&_dd_small]:text-[.78rem]
          [&_dd_small]:font-medium [&_dd_small]:text-ink-muted">
          <dt class="flex items-center gap-2.5 text-[.82rem] font-medium text-ink-muted"><span class="report-kpi-icon grid place-items-center w-9.5 h-9.5 flex-none rounded-lg bg-surface-selected text-accent"><ReceiptText :size="18" aria-hidden="true" /></span>Transaksi berhasil</dt>
          <dd class="m-0 text-[clamp(1.35rem,2.4vw,1.85rem)] font-semibold tracking-[-.03em] leading-[1.2] tabular-nums"><AnimatedNumber :value="summary.sales_count" /></dd>
        </div>
        <div v-for="method in summary.by_method" :key="method.method" class="report-kpi grid gap-2.5 content-start bg-surface border border-border-subtle rounded-2xl
          p-[clamp(16px,1.6vw,22px)] min-w-0 shadow-card wrap-anywhere">
          <dt class="flex items-center gap-2.5 text-[.82rem] font-medium text-ink-muted">
            <span class="report-kpi-icon grid place-items-center w-9.5 h-9.5 flex-none rounded-lg bg-surface-selected text-accent">
              <component :is="method.method === 'CASH' ? Banknote : Landmark" :size="18" aria-hidden="true" />
            </span>
            Omzet {{ saleMethods[method.method] }}
          </dt>
          <dd class="m-0 text-[clamp(1.35rem,2.4vw,1.85rem)] font-semibold tracking-[-.03em] leading-[1.2] tabular-nums"><AnimatedNumber :value="method.revenue_idr" format="rupiah" /><small class="block mt-1.5 text-[.78rem] font-medium text-ink-muted">{{ quantity(method.sales_count) }} transaksi</small></dd>
        </div>
      </dl>
    </section>

    <section class="report-card report-breakdown bg-surface border border-border-subtle rounded-2xl min-w-0 shadow-card
      [&>h2]:mb-3 p-0" aria-label="Rincian laporan">
      <div ref="tablist" class="report-tabs flex gap-1 overflow-x-auto py-2.5 px-3.5 border-b border-b-border-subtle
        [&_button:hover]:bg-surface-hover [&_button:hover]:text-ink
        [&_button[aria-selected='true']]:bg-surface-selected [&_button[aria-selected='true']]:text-accent
        [&_button[aria-selected='true']]:font-semibold
        [&_button[aria-selected='true']]:shadow-[inset_0_-2px_var(--color-focus)] max-[481px]:px-2 max-[481px]:gap-0" role="tablist" aria-label="Jenis rincian">
        <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 shrink-0 min-h-11 text-ink-muted bg-transparent border-0
          rounded-lg py-2 px-3.5 font-medium max-[481px]:flex-1 max-[481px]:px-2.5 max-[481px]:text-[.82rem]" v-for="(tab, index) in tabs" :id="`report-tab-${tab.key}`" :key="tab.key" type="button" role="tab"
          :aria-selected="tab.key === activeTab" :aria-controls="`report-panel-${tab.key}`" :tabindex="tab.key === activeTab ? 0 : -1"
          @click="activeTab = tab.key" @keydown="navigateTabs($event, index)">{{ tab.label }}</button>
      </div>
      <div v-for="tab in tabs" :id="`report-panel-${tab.key}`" :key="tab.key" :hidden="tab.key !== activeTab"
        role="tabpanel" :aria-labelledby="`report-tab-${tab.key}`" tabindex="0" class="report-tab-panel p-[clamp(16px,1.6vw,24px)] [&>*+*]:mt-3">
        <template v-if="tab.key === activeTab">
          <p class="report-muted text-ink-muted max-w-[75ch] m-0 text-[.84rem]">{{ tab.note }}</p>
          <ReportTable :kind="tab.key" :label="tab.label" :filters="applied" :period="period" :timezone="timezone" />
        </template>
      </div>
    </section>
  </main>
</template>
