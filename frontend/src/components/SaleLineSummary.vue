<script setup>
import { quantity, rupiah, unitName } from '../format.js'

defineProps({ line: { type: Object, required: true } })
</script>

<template>
  <div class="stack sale-line w-full min-w-0 grid justify-items-start [&>.table-scroll]:w-full [&>.entries]:w-full
    gap-[.35rem]">
    <div class="line-price flex flex-wrap justify-between gap-y-1 gap-x-4 w-full items-baseline tabular-nums">
      <div class="min-w-0 break-words">
        <strong>{{ line.product_name }}</strong>
        <small v-if="line.kind === 'THREAD' && line.weighed_kg" class="block text-muted mt-1">
          {{ quantity(line.quantity) }} {{ unitName(line.unit_label) }} · Timbang {{ quantity(line.weighed_kg) }} kg ({{ rupiah(line.unit_price_idr) }}/kg)
        </small>
        <small v-else-if="line.kind === 'THREAD'" class="block text-muted mt-1">
          {{ quantity(line.quantity) }} {{ unitName(line.unit_label) }} · Harga eceran
        </small>
        <small v-else class="block text-muted mt-1">{{ quantity(line.quantity) }} {{ unitName(line.unit_label) }} × {{ rupiah(line.unit_price_idr) }}</small>
      </div>
      <strong class="ms-auto text-right">{{ rupiah(line.subtotal_idr) }}</strong>
    </div>
    <details v-if="line.kind === 'THREAD' && line.stock_lines?.some(s => s.color_name)" open>
      <summary>Rincian stok per warna</summary>
      <ul class="sale-stock-lines mt-[.35rem] mr-0 mb-0 ml-0 ps-[1.3rem] [&_li]:py-[.2rem]">
        <li v-for="stock in line.stock_lines" :key="stock.stock_item_id">
          {{ stock.color_name }}: {{ quantity(stock.sale_quantity) }} {{ stock.base_unit }}
        </li>
      </ul>
    </details>
    <p v-else class="m-0 empty text-muted [.manager-shell_&]:text-ink-muted">{{ quantity(line.stock_lines[0].stock_quantity) }} {{ line.stock_lines[0].base_unit }} dari stok</p>
  </div>
</template>

