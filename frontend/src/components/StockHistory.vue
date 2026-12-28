<script setup>
import { computed, reactive, ref } from 'vue'
import PageFeedback from './PageFeedback.vue'
import { quantity, useManagerApi, usePages } from '../manager.js'
import { session } from '../session.js'
import { movementKinds, movementNote, stockChange } from '../stockMovement.js'

const props = defineProps({ itemId: String })
const { request } = useManagerApi()
const path = props.itemId ? `/stock-items/${props.itemId}/movements` : '/stock-movements'
const { rows, loading, error, total, page, pageSize, apply, reload, retry, goTo } = usePages(request, path)
const emptyFilters = { kind: '', date_from: '', date_to: '' }
const filters = reactive({ ...emptyFilters })
const filtered = ref(false)
const formatTime = computed(() => new Intl.DateTimeFormat('id-ID', {
  dateStyle: 'medium', timeStyle: 'short', timeZone: session.value?.timezone ?? 'Asia/Jakarta',
}))

function applyFilters() {
  filtered.value = Boolean(filters.kind || filters.date_from || filters.date_to)
  apply({ ...filters })
}

function resetFilters() {
  Object.assign(filters, emptyFilters)
  applyFilters()
}

applyFilters()
defineExpose({ reload })
</script>

<template>
    <section id="riwayat" class="panel stack grid gap-3.5 justify-items-start [&>.table-scroll]:w-full [&>.entries]:w-full bg-surface
      border border-border-subtle rounded-2xl p-[clamp(16px,1.6vw,24px)] shadow-card mb-4 wrap-break-word">
      <div class="history-heading flex w-full flex-wrap items-baseline justify-between gap-y-1 gap-x-3"><h2 class="m-0 text-[1.1rem]">Riwayat Stok</h2><small class="block text-muted mt-1">Waktu {{ session?.timezone ?? 'Asia/Jakarta' }}</small></div>
      <form class="movement-filters grid grid-cols-[repeat(3,minmax(0,1fr))_auto] items-end gap-3 w-full pb-4 border-b
        border-b-border-subtle [&.movement-filters_:is(input,select)]:w-full @max-[761px]:grid-cols-2
        @max-[761px]:[&.movement-filters_.sale-field:first-child]:col-span-full @max-[421px]:grid-cols-1
        @max-[421px]:[&.movement-filters_.sale-field:first-child]:col-auto" @submit.prevent="applyFilters">
        <div class="sale-field grid gap-2 min-w-0 max-w-full">
          <label class="font-semibold" for="movement-kind">Jenis perubahan</label>
          <select class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" id="movement-kind" v-model="filters.kind"><option value="">Semua jenis</option><option v-for="(label, kind) in movementKinds" :key="kind" :value="kind">{{ label }}</option></select>
        </div>
        <div class="sale-field grid gap-2 min-w-0 max-w-full">
          <label class="font-semibold" for="movement-from">Dari tanggal</label>
          <input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" id="movement-from" v-model="filters.date_from" type="date" :max="filters.date_to || undefined">
        </div>
        <div class="sale-field grid gap-2 min-w-0 max-w-full">
          <label class="font-semibold" for="movement-to">Sampai tanggal</label>
          <input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" id="movement-to" v-model="filters.date_to" type="date" :min="filters.date_from || undefined">
        </div>
        <div class="flex items-center gap-3 @max-[761px]:col-span-full @max-[761px]:justify-end @max-[481px]:grid @max-[481px]:grid-cols-2 @max-[481px]:w-full">
          <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary min-h-11 border border-primary rounded-lg
            py-2.5 px-4 font-semibold bg-primary text-white">Filter</button>
          <button type="button" class="filter-reset min-h-11 cursor-pointer rounded-lg border border-action-red bg-action-red px-4 font-semibold text-white hover:brightness-90" aria-label="Reset filter" @click="resetFilters">Reset</button>
        </div>
      </form>
      <ul v-if="rows.length" class="movement-mobile table-cards-viewport hidden @max-[761px]:grid @max-[761px]:list-none @max-[761px]:m-0 @max-[761px]:p-0
        @max-[761px]:w-full @max-[761px]:[&.movement-mobile_li]:grid @max-[761px]:[&.movement-mobile_li]:gap-1.5
        @max-[761px]:[&.movement-mobile_li]:py-3 @max-[761px]:[&.movement-mobile_li]:border-t
        @max-[761px]:[&.movement-mobile_li]:border-t-border @max-[761px]:[&.movement-mobile_time]:text-ink-muted
        @max-[761px]:[&.movement-mobile_time]:text-[.875rem] @max-[761px]:[&.movement-mobile_.change]:text-[1.1rem]
        @max-[761px]:[&.movement-mobile_.change]:font-semibold @max-[761px]:[&.movement-mobile_.change]:tabular-nums
        @max-[761px]:[&.movement-mobile_dl]:grid @max-[761px]:[&.movement-mobile_dl]:grid-cols-[auto_minmax(0,1fr)]
        @max-[761px]:[&.movement-mobile_dl]:gap-y-1 @max-[761px]:[&.movement-mobile_dl]:gap-x-3
        @max-[761px]:[&.movement-mobile_dl]:m-0 @max-[761px]:[&.movement-mobile_dt]:text-ink-muted
        @max-[761px]:[&.movement-mobile_dt]:text-[.8rem] @max-[761px]:[&.movement-mobile_dd]:tabular-nums">
        <li v-for="movement in rows" :key="`${movement.event_id}-${movement.stock_item_id}`">
          <span class="font-normal text-ink">{{ movement.product_name }}<template v-if="movement.color_name"> · {{ movement.color_name }}</template></span>
          <div class="movement-mobile-head @max-[761px]:flex @max-[761px]:flex-wrap @max-[761px]:justify-between
            @max-[761px]:items-baseline @max-[761px]:gap-y-1 @max-[761px]:gap-x-3">
            <time :datetime="movement.occurred_at">{{ formatTime.format(new Date(movement.occurred_at)) }}</time>
          </div>
          <p class="m-0 change [&.delta]:text-accent text-accent [&.delta.decrease]:text-status-pending
            [&.change.decrease]:text-status-pending" :class="{ decrease: movement.delta.startsWith('-') }">Perubahan: {{ stockChange(movement) }}</p>
          <dl class="m-0">
            <div><dt>Sisa Stok</dt><dd class="m-0">{{ quantity(movement.balance_after) }} {{ movement.base_unit }}</dd></div>
            <div><dt>Keterangan</dt><dd class="m-0">{{ movementNote(movement) }}</dd></div>
          </dl>
        </li>
      </ul>
      <div v-if="rows.length" class="table-scroll movement-table w-full overflow-x-auto [&.movement-table_.amount]:text-right
        [&.movement-table_.amount]:tabular-nums [&.movement-table_.amount]:whitespace-nowrap
        [&.movement-table_.delta]:font-semibold @max-[761px]:hidden" tabindex="0" role="region" aria-label="Tabel riwayat mutasi stok">
        <table class="w-full min-w-[900px] table-fixed border-collapse text-left">
          <colgroup>
            <col class="w-[13rem]" />
            <col class="w-[28%]" />
            <col class="w-[7.5rem]" />
            <col class="w-[7.5rem]" />
            <col />
          </colgroup>
          <thead class="bg-canvas-subtle text-ink-muted text-[.8125rem]"><tr>
            <th class="py-3 px-4 border-b border-b-border-subtle align-middle whitespace-nowrap" scope="col">Waktu</th>
            <th class="py-3 px-4 border-b border-b-border-subtle align-middle whitespace-nowrap" scope="col">Produk</th>
            <th scope="col" class="py-3 px-4 border-b border-b-border-subtle align-middle amount whitespace-nowrap">Perubahan</th>
            <th scope="col" class="py-3 px-4 border-b border-b-border-subtle align-middle amount whitespace-nowrap">Sisa Stok</th>
            <th class="py-3 px-4 border-b border-b-border-subtle align-middle whitespace-nowrap" scope="col">Keterangan</th>
          </tr></thead>
          <tbody>
            <tr v-for="movement in rows" :key="`${movement.event_id}-${movement.stock_item_id}`" class="[&:last-child>td]:border-b-0 [&:last-child>th]:border-b-0">
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle whitespace-nowrap tabular-nums"><time :datetime="movement.occurred_at">{{ formatTime.format(new Date(movement.occurred_at)) }}</time></td>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle wrap-break-word font-normal">{{ movement.product_name }}<small class="block text-muted mt-1" v-if="movement.color_name">{{ movement.color_name }}</small></td>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle amount delta text-accent [&.delta.decrease]:text-status-pending" :class="{ decrease: movement.delta.startsWith('-') }">{{ stockChange(movement) }}</td>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle amount"><strong>{{ quantity(movement.balance_after) }} {{ movement.base_unit }}</strong></td>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle wrap-break-word">{{ movementNote(movement) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <PageFeedback :loading="loading" :error="error" :total="total" :page="page" :page-size="pageSize" unit="mutasi"
        :empty="rows.length ? '' : filtered ? 'Tidak ada mutasi yang cocok. Ubah filter atau pilih Reset.' : 'Belum ada mutasi. Stok berubah lewat stok masuk, penyesuaian, atau penjualan.'"
        @retry="retry" @page="goTo" />
    </section>
</template>

