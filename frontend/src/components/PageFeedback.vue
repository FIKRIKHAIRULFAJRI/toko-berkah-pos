<script setup>
import { computed, ref } from 'vue'
import { ChevronLeft, ChevronRight } from '@lucide/vue'

const props = defineProps({
  loading: Boolean,
  error: String,
  empty: String,
  total: { type: Number, default: 0 },
  page: { type: Number, default: 1 },
  pageSize: { type: Number, default: 10 },
  unit: { type: String, default: 'baris' },
})
const emit = defineEmits(['retry', 'page'])
const root = ref(null)

const totalPages = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize)))
const rangeStart = computed(() => props.total ? (props.page - 1) * props.pageSize + 1 : 0)
const rangeEnd = computed(() => Math.min(props.page * props.pageSize, props.total))
const pageItems = computed(() => {
  const count = totalPages.value
  if (count <= 7) return Array.from({ length: count }, (_, index) => index + 1)
  const current = props.page
  let start = Math.max(2, current - 1)
  let end = Math.min(count - 1, current + 1)
  if (current <= 4) { start = 2; end = 5 }
  if (current >= count - 3) { start = count - 4; end = count - 1 }
  const items = [1]
  if (start > 2) items.push('…')
  for (let n = start; n <= end; n++) items.push(n)
  if (end < count - 1) items.push('…')
  items.push(count)
  return items
})
const pagerBox = 'inline-grid size-11 place-items-center rounded-lg border text-base font-semibold leading-none tabular-nums transition-colors duration-150 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus disabled:cursor-not-allowed motion-reduce:transition-none'
const pagerIdle = 'border-border-subtle bg-surface text-ink enabled:hover:bg-surface-hover disabled:opacity-40'
const pagerActive = 'border-primary bg-primary text-white'

function changePage(next) {
  if (props.loading || next < 1 || next > totalPages.value || next === props.page) return
  emit('page', next)
  const panel = root.value?.closest('section, .panel')
  if (panel) {
    panel.style.scrollMarginTop = '1rem'
    const reduced = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
    panel.scrollIntoView({ block: 'start', behavior: reduced ? 'auto' : 'smooth' })
  }
}
</script>

<template>
  <div ref="root" class="contents">
    <p v-if="loading && !total" class="table-footer m-0 text-[.85rem] text-ink-muted" role="status">Memuat data</p>
    <div v-else-if="error" class="table-footer grid w-full justify-items-start gap-3">
      <p class="m-0 error text-action-red" role="alert">{{ error }}</p>
      <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary border rounded-lg py-2.5
        px-4 font-semibold bg-surface text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" type="button" @click="$emit('retry')">Coba lagi</button>
    </div>
    <p v-else-if="empty && !total" class="m-0 empty text-muted [.manager-shell_&]:text-ink-muted">{{ empty }}</p>
    <div v-else-if="total > 0" class="table-footer flex w-full flex-col gap-3 border-t border-border-subtle pt-3 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between sm:gap-x-4"
      :aria-busy="loading">
      <p class="m-0 text-[.8125rem] leading-5 text-ink-muted tabular-nums" role="status" aria-live="polite">
        Menampilkan <span class="font-medium text-ink">{{ rangeStart }}–{{ rangeEnd }}</span> dari {{ total }} {{ unit }}<span v-if="loading"> · Memuat…</span>
      </p>
      <nav v-if="totalPages > 1" class="flex w-full items-center justify-between gap-3 sm:w-auto sm:justify-end sm:ms-auto" aria-label="Navigasi halaman">
        <button type="button" :class="[pagerBox, pagerIdle]"
          :disabled="loading || page <= 1" aria-label="Halaman sebelumnya" @click="changePage(page - 1)">
          <ChevronLeft :size="18" :stroke-width="2" aria-hidden="true" />
        </button>
        <span class="text-base font-semibold text-ink tabular-nums sm:hidden" aria-hidden="true">{{ page }}<span class="px-1 font-medium text-ink-muted">/</span>{{ totalPages }}</span>
        <span class="sr-only sm:hidden" aria-live="polite">Halaman {{ page }} dari {{ totalPages }}</span>
        <div class="hidden items-center gap-3 sm:flex">
          <template v-for="(item, index) in pageItems" :key="typeof item === 'number' ? item : `ellipsis-${index}`">
            <span v-if="item === '…'" :class="[pagerBox, 'border-border-subtle bg-surface text-ink-muted']" aria-hidden="true">…</span>
            <button v-else type="button"
              :class="[pagerBox, item === page ? pagerActive : pagerIdle]"
              :aria-label="`Halaman ${item}`" :aria-current="item === page ? 'page' : undefined"
              :disabled="loading" @click="changePage(item)">{{ item }}</button>
          </template>
        </div>
        <button type="button" :class="[pagerBox, pagerIdle]"
          :disabled="loading || page >= totalPages" aria-label="Halaman berikutnya" @click="changePage(page + 1)">
          <ChevronRight :size="18" :stroke-width="2" aria-hidden="true" />
        </button>
      </nav>
    </div>
  </div>
</template>
