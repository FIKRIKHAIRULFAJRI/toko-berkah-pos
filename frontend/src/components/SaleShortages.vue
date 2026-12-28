<script setup>
import { quantity } from '../format.js'

defineProps({
  shortages: { type: Array, required: true },
  stockNames: { type: Map, required: true },
})
</script>

<template>
  <div v-if="shortages.length" class="stack grid gap-3.5 justify-items-start [&>.table-scroll]:w-full [&>.entries]:w-full" role="alert">
    <strong>Stok tidak cukup. Transfer tetap menunggu konfirmasi.</strong>
    <ul class="sale-stock-lines mt-[.35rem] mr-0 mb-0 ml-0 ps-[1.3rem] [&_li]:py-[.2rem]">
      <li v-for="stock in shortages" :key="stock.stock_item_id">
        {{ stockNames.get(stock.stock_item_id) ?? `Stok #${stock.stock_item_id}` }}:
        perlu {{ quantity(stock.required) }} {{ stock.base_unit }}, tersedia {{ quantity(stock.available) }} {{ stock.base_unit }}.
      </li>
    </ul>
    <slot />
  </div>
</template>
