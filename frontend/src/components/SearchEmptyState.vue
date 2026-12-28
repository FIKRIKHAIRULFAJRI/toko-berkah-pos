<script setup>
import { SearchX } from '@lucide/vue'

defineProps({
  query: { type: String, default: '' },
  title: { type: String, default: 'Barang tidak ditemukan' },
  hint: { type: String, default: 'Periksa ejaan atau hapus kata kunci untuk melihat semua daftar.' },
})
</script>

<template>
  <div class="search-empty grid w-full justify-items-center content-center gap-2 py-8 px-4 text-center" role="status">
    <span class="grid size-12 place-items-center rounded-xl bg-canvas-subtle text-ink-muted mb-1" aria-hidden="true">
      <SearchX :size="24" :stroke-width="1.6" />
    </span>
    <p class="m-0 text-[.98rem] font-semibold text-ink">{{ title }}</p>
    <p v-if="query" class="m-0 max-w-[42ch] text-[.85rem] leading-relaxed text-ink-muted wrap-anywhere">
      Tidak ada hasil untuk <strong class="font-semibold text-ink">“{{ query }}”</strong>. {{ hint }}
    </p>
    <p v-else class="m-0 max-w-[42ch] text-[.85rem] leading-relaxed text-ink-muted">{{ hint }}</p>
  </div>
</template>
