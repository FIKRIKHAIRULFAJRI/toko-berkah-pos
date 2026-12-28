<script setup>
import { computed, onUnmounted, reactive, ref, watch } from 'vue'
import { Pencil, Search } from '@lucide/vue'
import StockEditorDialog from '../components/StockEditorDialog.vue'
import StockHistory from '../components/StockHistory.vue'
import { movementNote, stockChange } from '../stockMovement.js'
import { useRoute, useRouter } from 'vue-router'
import PageFeedback from '../components/PageFeedback.vue'
import SearchEmptyState from '../components/SearchEmptyState.vue'
import { activeLabel, quantity, useManagerApi, usePages } from '../manager.js'
import { notify, refreshBadges } from '../notifications.js'

const route = useRoute()
const router = useRouter()
const { request } = useManagerApi()
const filters = reactive({ q: '', out_of_stock: '' })
const selected = ref(null)
const history = ref(null)
let timer
onUnmounted(() => clearTimeout(timer))
const applied = computed(() => ({
  q: typeof route.query.q === 'string' ? route.query.q.trim() : '',
  out_of_stock: ['true', 'false'].includes(route.query.out_of_stock) ? route.query.out_of_stock : '',
}))
const filtered = computed(() => Boolean(applied.value.q || applied.value.out_of_stock))
const { rows, loading, error, total, page, pageSize, apply, reload, retry, goTo } = usePages(request, '/stock-items', withLatestMovement)

// Older stock lists omit latest_movement. A present null already means no history.
function withLatestMovement(items, options) {
  return Promise.all(items.map(async item => {
    if ('latest_movement' in item) return item
    try {
      const page = await request(`/stock-items/${item.id}/movements?limit=1`, { ...options, page: true })
      return { ...item, latest_movement: page.data[0] ?? null }
    } catch {
      return item
    }
  }))
}

function search() {
  clearTimeout(timer)
  const q = filters.q.trim()
  const query = {}
  if (q) query.q = q
  if (filters.out_of_stock) query.out_of_stock = filters.out_of_stock
  router.replace({ path: '/stok', query })
}

function scheduleSearch() {
  clearTimeout(timer)
  if (!filters.q.trim()) {
    search()
    return
  }
  timer = setTimeout(search, 250)
}
function saved(message, tone = 'success', detail = '') {
  notify(message, tone, { detail })
  reload()
  history.value?.reload()
  refreshBadges()
}

watch(applied, next => {
  clearTimeout(timer)
  if (filters.q.trim() !== next.q) filters.q = next.q
  filters.out_of_stock = next.out_of_stock
  apply(next)
}, { immediate: true })
</script>

<template>
  <main class="page-width dashboard w-[min(calc(100%_-_2rem),72rem)] mx-auto py-[clamp(20px,3vw,36px)] @container">
    <div class="dashboard-heading flex justify-between gap-2.5 flex-wrap [&_h1+p]:mt-[.6rem] [&_h1+p]:text-muted mb-5
      items-start [.manager-shell_&_h1+p:not(.status-line)]:mt-1.5
      [.manager-shell_&_h1+p:not(.status-line)]:text-ink-muted
      [.manager-shell_&_h1+p:not(.status-line)]:text-[.86rem] [.manager-shell_&_h1+p:not(.status-line)]:max-w-[75ch]">
      <div>
        <h1 class="m-0 text-[clamp(1.5rem,3vw,2rem)] tracking-[-.035em] leading-[1.15]">Daftar Stok</h1>
        <p class="m-0">Pantau Total Stok dan mutasi barang per produk atau warna</p>
      </div>
    </div>
    <StockEditorDialog v-if="selected" :item="selected" @closed="selected = null" @saved="saved" />
    <section class="panel stack grid gap-3.5 justify-items-start [&>.table-scroll]:w-full [&>.entries]:w-full bg-surface
      border border-border-subtle rounded-2xl p-[clamp(16px,1.6vw,24px)] shadow-card mb-4 wrap-anywhere" aria-label="Persediaan toko">
      <form class="form-row stock-filters flex flex-wrap gap-3 [&_label]:grid [&_label]:gap-2 [&_label]:min-w-0
        [&_label]:max-w-full [&_.form-message]:flex-[0_0_100%] [dialog_&:has(>button)]:w-full
        [dialog_&:has(>button)]:justify-end [dialog_&:has(>button)]:gap-2 w-full border-b border-b-border-subtle pb-4
        items-end [&.stock-filters>label]:flex-[0_1_26rem] [&.stock-filters>label]:w-full @max-[601px]:grid
        @max-[601px]:grid-cols-1 @max-[601px]:[&.stock-filters>label]:basis-[auto]" @submit.prevent="search">
        <label class="font-semibold">Cari barang atau warna
          <span class="stock-search relative grid items-center [&.stock-search_svg]:absolute [&.stock-search_svg]:start-3
            [&.stock-search_svg]:text-ink-muted [&.stock-search_svg]:pointer-events-none [&.stock-search_input]:w-full
            [&.stock-search_input]:ps-10">
            <Search :size="18" aria-hidden="true" />
            <input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" v-model="filters.q" type="search" placeholder="Misalnya Jarum atau Biru" maxlength="160" @input="scheduleSearch">
          </span>
        </label>
      </form>
      <div v-if="rows.length" class="table-scroll inventory w-full overflow-x-auto
        [&.inventory_td:last-child]:text-right [&.inventory_thead_th:last-child]:text-right
        [&.inventory_a]:underline-offset-3 @min-[601px]:[&.inventory_.balance]:w-[12rem]
        @min-[601px]:[&.inventory_thead_th:nth-child(4)]:w-[9rem]
        @min-[601px]:[&.inventory_tbody_td:nth-child(4)]:w-[9rem]
        @min-[601px]:[&.inventory_thead_th:last-child]:w-[6rem] @min-[601px]:[&.inventory_tbody_td:last-child]:w-[6rem]
        @max-[601px]:[&.inventory_table]:block @max-[601px]:[&.inventory_tbody]:block
        @max-[601px]:[&.inventory_thead]:absolute @max-[601px]:[&.inventory_thead]:w-0.25
        @max-[601px]:[&.inventory_thead]:h-0.25 @max-[601px]:[&.inventory_thead]:overflow-hidden
        @max-[601px]:[&.inventory_thead]:[clip-path:inset(50%)] @max-[601px]:[&.inventory_tbody_tr]:grid
        @max-[601px]:[&.inventory_tbody_tr]:grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)]
        @max-[601px]:[&.inventory_tbody_tr]:gap-y-3.5 @max-[601px]:[&.inventory_tbody_tr]:gap-x-4.5
        @max-[601px]:[&.inventory_tbody_tr]:py-4 @max-[601px]:[&.inventory_tbody_tr]:border-b
        @max-[601px]:[&.inventory_tbody_tr]:border-b-border-subtle @max-[601px]:[&.inventory_tbody_tr]:wrap-anywhere
        @max-[601px]:[&.inventory_tbody_tr:last-child]:border-b-0 @max-[601px]:[&.inventory_tbody_:is(th,td)]:p-0
        @max-[601px]:[&.inventory_tbody_:is(th,td)]:border-0 @max-[601px]:[&.inventory_td:last-child]:text-right"
        tabindex="0" role="region" aria-label="Tabel daftar stok">
        <table class="w-full border-collapse text-left">
           <thead class="bg-canvas-subtle text-ink-muted text-[.8125rem]"><tr><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Produk</th><th scope="col" class="py-3 px-4 border-b border-b-border-subtle align-middle balance text-right tabular-nums
             [&.balance_strong]:whitespace-nowrap">Total Stok</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Keterangan</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Status Produk</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Aksi</th></tr></thead>
          <tbody>
            <tr v-for="item in rows" :key="item.id">
              <th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="row">{{ item.product_name }}<small class="block text-muted mt-1" v-if="item.color_name">Warna: {{ item.color_name }}</small></th>
                <td class="py-3 px-4 border-b border-b-border-subtle align-middle balance text-right tabular-nums"><span class="mobile-label hidden @max-[601px]:block @max-[601px]:text-ink-muted @max-[601px]:text-[.76rem]
                  @max-[601px]:font-normal">Total Stok</span><span class="whitespace-nowrap font-normal">{{ quantity(item.quantity) }} {{ item.base_unit }}</span><small v-if="Number(item.quantity) === 0" class="block mt-1 depleted text-status-inactive font-medium">Stok habis</small></td>
               <td class="py-3 px-4 border-b border-b-border-subtle align-middle movement-note text-ink-muted @max-[601px]:col-span-full">
                 <span class="mobile-label hidden @max-[601px]:block @max-[601px]:text-ink-muted @max-[601px]:text-[.76rem]
                   @max-[601px]:font-normal">Keterangan</span>
                 <template v-if="item.latest_movement">{{ stockChange(item.latest_movement) }} — {{ movementNote(item.latest_movement) }}</template>
                 <template v-else>{{ item.latest_movement === null ? 'Belum ada perubahan stok' : 'Keterangan belum tersedia' }}</template>
               </td>
               <td class="py-3 px-4 border-b border-b-border-subtle align-middle"><span class="mobile-label hidden @max-[601px]:block @max-[601px]:text-ink-muted @max-[601px]:text-[.76rem]
                 @max-[601px]:font-normal">Status Produk</span><span class="status-chip inline-flex items-center gap-1.5 py-[.22rem] px-[.6rem] rounded-full bg-surface-hover
                 text-ink-muted text-[.78rem] font-medium leading-[1.5] whitespace-nowrap before:content-[''] before:w-1.5
                 before:h-1.5 before:rounded-full before:bg-current before:flex-none
                 [&[data-tone='active']]:bg-status-active-bg [&[data-tone='active']]:text-status-active
                 [&[data-tone='active']::before]:bg-status-active-bright [&[data-tone='inactive']]:bg-status-inactive-bg
                 [&[data-tone='inactive']]:text-status-inactive [&[data-tone='pending']]:bg-status-pending-bg
                 [&[data-tone='pending']]:text-status-pending" :data-tone="item.product_is_active ? 'active' : 'inactive'">{{ activeLabel(item.product_is_active) }}</span></td>
               <td class="py-3 px-4 border-b border-b-border-subtle align-middle"><button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary edit-stock border border-primary
                 rounded-lg font-semibold bg-primary text-white
                 inline-grid place-items-center w-10 h-10 max-sm:w-11 max-sm:h-11 p-0" aria-haspopup="dialog" :aria-label="`Kelola stok ${item.product_name} ${item.color_name || ''}`" title="Kelola stok" @click="selected = item"><Pencil :size="18" aria-hidden="true" /></button></td>
            </tr>
          </tbody>
        </table>
      </div>
      <SearchEmptyState v-if="!loading && !error && !rows.length && filtered" :query="applied.q"
        title="Stok tidak ditemukan"
        :hint="applied.q ? 'Periksa ejaan atau hapus kata kunci untuk melihat semua stok.' : 'Tidak ada stok yang sesuai dengan filter ini.'" />
      <PageFeedback :loading="loading" :error="error" :total="total" :page="page" :page-size="pageSize" unit="stok"
        :empty="rows.length || filtered ? '' : 'Belum ada stok. Atur identitas stok di halaman Produk.'" @retry="retry" @page="goTo" />
    </section>
    <StockHistory ref="history" />
  </main>
</template>

