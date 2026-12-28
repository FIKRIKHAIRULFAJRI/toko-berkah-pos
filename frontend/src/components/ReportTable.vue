<script setup>
import { computed, watch } from 'vue'
import { quantity, rupiah, unitName } from '../format.js'
import { productPricingLabel, usePages } from '../manager.js'
import { saleMethods } from '../sales.js'
import { useSessionApi } from '../session.js'
import PageFeedback from './PageFeedback.vue'

const props = defineProps({
  kind: { type: String, required: true },
  filters: { type: Object, required: true },
  period: { type: String, required: true },
  timezone: { type: String, required: true },
  label: { type: String, required: true },
})
const { request } = useSessionApi()
const { rows, loading, error, total, page, pageSize, apply, retry, goTo } = usePages(request, `/reports/sales/${props.kind}`)
const empty = {
  transactions: 'Tidak ada transaksi Berhasil',
  products: 'Tidak ada produk terjual',
}
const formatTime = computed(() => new Intl.DateTimeFormat('id-ID', {
  dateStyle: 'medium', timeStyle: 'short', timeZone: props.timezone,
}))

watch(() => props.filters, (filters) => apply(filters), { immediate: true })
</script>

<template>
  <div v-if="rows.length" class="table-scroll report-table-scroll w-full overflow-x-auto max-[641px]:hidden" tabindex="0" role="region" :aria-label="`Tabel ${label}`">
    <table v-if="kind === 'transactions'" class="w-full border-collapse text-left report-table">
      <thead class="bg-canvas-subtle text-ink-muted text-[.8125rem]"><tr>
        <th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Nomor transaksi</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Waktu konfirmasi</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Metode</th>
        <th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Nama pengirim</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Kasir</th><th scope="col" class="py-3 px-4 border-b border-b-border-subtle align-middle report-number text-right whitespace-nowrap tabular-nums">Total</th>
      </tr></thead>
      <tbody><tr v-for="row in rows" :key="row.id">
        <th class="py-3 px-4 border-b border-b-border-subtle align-middle whitespace-normal min-w-[9rem]" scope="row"><strong class="font-semibold text-ink">{{ row.sale_number }}</strong></th>
        <td class="py-3 px-4 border-b border-b-border-subtle align-middle wrap-anywhere"><time class="whitespace-nowrap" :datetime="row.confirmed_at">{{ formatTime.format(new Date(row.confirmed_at)) }}</time></td>
        <td class="py-3 px-4 border-b border-b-border-subtle align-middle wrap-anywhere">{{ saleMethods[row.method] }}</td><td class="py-3 px-4 border-b border-b-border-subtle align-middle wrap-anywhere">{{ row.sender_name ?? '—' }}</td><td class="py-3 px-4 border-b border-b-border-subtle align-middle wrap-anywhere">{{ row.confirmer_name }}</td>
        <td class="py-3 px-4 border-b border-b-border-subtle align-middle report-number wrap-anywhere text-right whitespace-nowrap
          tabular-nums">{{ rupiah(row.total_idr) }}</td>
      </tr></tbody>
    </table>
    <table v-else-if="kind === 'products'" class="w-full border-collapse text-left report-table [&_time]:whitespace-nowrap [&_a]:text-accent [&_a]:font-medium
      [&_a]:underline-offset-3">
      <thead class="bg-canvas-subtle text-ink-muted text-[.8125rem]"><tr>
        <th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Produk</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Jenis</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Satuan jual</th>
        <th scope="col" class="py-3 px-4 border-b border-b-border-subtle align-middle report-number text-right whitespace-nowrap tabular-nums">Jumlah / berat</th><th scope="col" class="py-3 px-4 border-b border-b-border-subtle align-middle report-number text-right whitespace-nowrap tabular-nums">Omzet</th>
      </tr></thead>
      <tbody><tr v-for="row in rows" :key="`${row.product_id}:${row.unit_label}`">
        <th class="py-3 px-4 border-b border-b-border-subtle align-middle whitespace-normal min-w-[9rem]" scope="row">{{ row.product_name }}</th><td class="py-3 px-4 border-b border-b-border-subtle align-middle wrap-anywhere">{{ productPricingLabel(row) }}</td><td class="py-3 px-4 border-b border-b-border-subtle align-middle wrap-anywhere">{{ unitName(row.unit_label) }}</td>
        <td class="py-3 px-4 border-b border-b-border-subtle align-middle report-number wrap-anywhere text-right whitespace-nowrap
          tabular-nums">{{ quantity(row.quantity) }}</td><td class="py-3 px-4 border-b border-b-border-subtle align-middle report-number wrap-anywhere text-right whitespace-nowrap
          tabular-nums">{{ rupiah(row.revenue_idr) }}</td>
      </tr></tbody>
    </table>
  </div>
  <ul v-if="rows.length" class="report-cards table-cards-viewport hidden list-none m-0 p-0 max-[641px]:grid">
    <template v-if="kind === 'transactions'">
      <li v-for="row in rows" :key="row.id" class="report-card-item grid gap-2 py-3 border-t border-t-border-subtle [&:first-child]:border-t-0">
        <div class="report-card-head flex flex-wrap items-baseline justify-between gap-y-1 gap-x-3">
          <strong class="font-semibold text-ink">{{ row.sale_number }}</strong>
          <span class="report-card-amount grid justify-items-end"><small class="block mt-0 text-[.75rem] text-ink-muted">Total</small><strong class="tabular-nums">{{ rupiah(row.total_idr) }}</strong></span>
        </div>
        <dl class="grid grid-cols-2 gap-y-1.5 gap-x-3 m-0">
          <div><dt class="text-ink-muted text-[.78rem]">Waktu konfirmasi</dt><dd class="m-0 wrap-anywhere tabular-nums"><time :datetime="row.confirmed_at">{{ formatTime.format(new Date(row.confirmed_at)) }}</time></dd></div>
          <div><dt class="text-ink-muted text-[.78rem]">Metode</dt><dd class="m-0 wrap-anywhere tabular-nums">{{ saleMethods[row.method] }}</dd></div>
          <div v-if="row.sender_name"><dt class="text-ink-muted text-[.78rem]">Nama pengirim</dt><dd class="m-0 wrap-anywhere tabular-nums">{{ row.sender_name }}</dd></div>
          <div><dt class="text-ink-muted text-[.78rem]">Kasir</dt><dd class="m-0 wrap-anywhere tabular-nums">{{ row.confirmer_name }}</dd></div>
        </dl>
      </li>
    </template>
    <template v-else-if="kind === 'products'">
      <li v-for="row in rows" :key="`${row.product_id}:${row.unit_label}`" class="report-card-item grid gap-2 py-3 border-t border-t-border-subtle [&:first-child]:border-t-0">
        <div class="report-card-head flex flex-wrap items-baseline justify-between gap-y-1 gap-x-3">
          <strong class="tabular-nums">{{ row.product_name }}</strong>
          <span class="report-card-amount grid justify-items-end"><small class="block mt-0 text-[.75rem] text-ink-muted">Omzet</small><strong class="tabular-nums">{{ rupiah(row.revenue_idr) }}</strong></span>
        </div>
        <dl class="grid grid-cols-2 gap-y-1.5 gap-x-3 m-0">
          <div><dt class="text-ink-muted text-[.78rem]">Jenis</dt><dd class="m-0 wrap-anywhere tabular-nums">{{ productPricingLabel(row) }}</dd></div>
          <div><dt class="text-ink-muted text-[.78rem]">Satuan jual</dt><dd class="m-0 wrap-anywhere tabular-nums">{{ unitName(row.unit_label) }}</dd></div>
          <div><dt class="text-ink-muted text-[.78rem]">Jumlah / berat</dt><dd class="m-0 wrap-anywhere tabular-nums">{{ quantity(row.quantity) }}</dd></div>
        </dl>
      </li>
    </template>
  </ul>
  <PageFeedback :loading="loading" :error="error" :total="total" :page="page" :page-size="pageSize" unit="baris"
    :empty="rows.length ? '' : `${empty[kind]} pada ${period} untuk filter aktif.`"
    @retry="retry" @page="goTo" />
</template>
