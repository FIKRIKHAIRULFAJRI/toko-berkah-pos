<script setup>
import { computed, ref, watch } from 'vue'
import { ChartNoAxesCombined } from '@lucide/vue'
import { rupiah } from '../format.js'

const props = defineProps({ entries: { type: Array, required: true } })
const selected = ref(0)
watch(() => props.entries, rows => { selected.value = Math.max(0, rows.length - 1) }, { immediate: true })

const dateFormat = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' })
const shortDateFormat = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', timeZone: 'UTC' })
const date = day => dateFormat.format(new Date(`${day}T00:00:00Z`))
const shortDate = day => shortDateFormat.format(new Date(`${day}T00:00:00Z`))
const maximum = computed(() => props.entries.reduce((max, row) => {
  const amount = BigInt(row.revenue_idr)
  return amount > max ? amount : max
}, 0n))
const midpoint = computed(() => (maximum.value > 0n ? maximum.value / 2n : 0n))
const points = computed(() => props.entries.map((row, index) => ({
  x: props.entries.length === 1 ? 50 : index * 100 / (props.entries.length - 1),
  y: maximum.value ? 100 - Number(BigInt(row.revenue_idr) * 10000n / maximum.value) / 100 : 100,
})))
const line = computed(() => points.value.map(({ x, y }, i, all) => {
  if (!i) return `M ${x} ${y}`
  const prev = all[i - 1]
  const mid = (prev.x + x) / 2
  return `C ${mid} ${prev.y}, ${mid} ${y}, ${x} ${y}`
}).join(' '))
const current = computed(() => props.entries[selected.value])

function selectAt(event) {
  const rect = event.currentTarget.getBoundingClientRect()
  const ratio = Math.max(0, Math.min(1, (event.clientX - rect.left) / rect.width))
  selected.value = Math.round(ratio * (points.value.length - 1))
}
function navigate(event) {
  const last = points.value.length - 1
  const next = { ArrowRight: selected.value + 1, ArrowUp: selected.value + 1,
    ArrowLeft: selected.value - 1, ArrowDown: selected.value - 1, Home: 0, End: last }[event.key]
  if (next === undefined) return
  event.preventDefault()
  selected.value = Math.max(0, Math.min(last, next))
}
</script>

<template>
  <section class="panel revenue-trend bg-white border border-border rounded-xl p-4 wrap-anywhere mb-4
    [.manager-shell_&]:bg-surface [.manager-shell_&]:border [.manager-shell_&]:border-border-subtle
    [.manager-shell_&]:rounded-2xl [.manager-shell_&]:p-[clamp(16px,1.6vw,24px)] [.manager-shell_&]:shadow-card
    [.manager-shell_&]:mb-4 [.manager-shell_&]:wrap-anywhere" aria-labelledby="trend-title">
    <div class="trend-head flex flex-wrap items-start justify-between gap-y-3 gap-x-4 mb-4">
      <div class="trend-title flex items-center gap-2.5 min-w-0 [&.trend-title_h2]:m-0">
        <span class="icon-tile grid place-items-center w-9 h-9 flex-none rounded-lg bg-surface-selected text-accent
          [&.icon-tile_svg]:w-4.5 [&.icon-tile_svg]:h-4.5"><ChartNoAxesCombined :size="18" aria-hidden="true" /></span>
        <div>
          <h2 class="m-0 text-[1.1rem]" id="trend-title">Tren omzet</h2>
          <p v-if="entries.length" class="m-0 trend-period mt-0.5 mr-0 mb-0 ml-0 text-ink-muted text-[.78rem]">
            {{ date(entries[0].date) }}<template v-if="entries.length > 1"> – {{ date(entries.at(-1).date) }}</template>
          </p>
        </div>
      </div>
      <div v-if="current" class="text-right tabular-nums" aria-live="polite">
        <span class="block text-[.78rem] text-ink-muted">{{ date(current.date) }}</span>
        <strong class="block text-[1.05rem] font-semibold leading-tight text-ink">{{ rupiah(current.revenue_idr) }}</strong>
      </div>
    </div>
    <p v-if="!entries.length" class="m-0 empty text-muted [.manager-shell_&]:text-ink-muted">Tidak ada data omzet untuk periode ini.</p>
    <template v-else>
      <div class="chart grid grid-cols-[auto_minmax(0,1fr)] gap-y-2 gap-x-3 mt-0 mr-1.5 mb-4 ml-0 text-ink-muted text-[.78rem]">
        <div class="scale flex flex-col justify-between text-right max-w-[12ch] wrap-anywhere tabular-nums" aria-hidden="true">
          <span>{{ maximum ? rupiah(maximum.toString()) : '' }}</span>
          <span>{{ maximum ? rupiah(midpoint.toString()) : '' }}</span>
          <span>Rp0</span>
        </div>
        <div class="plot relative h-[clamp(200px,20vw,260px)] cursor-crosshair touch-pan-y [&.plot_svg]:w-full [&.plot_svg]:h-full
          [&.plot_svg]:overflow-visible" tabindex="0" role="slider" aria-label="Omzet harian"
          :aria-valuemin="1" :aria-valuemax="entries.length" :aria-valuenow="selected + 1"
          :aria-valuetext="`${date(current.date)}, ${rupiah(current.revenue_idr)}`"
          @pointermove="selectAt" @pointerdown="selectAt" @keydown="navigate">
          <svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
            <defs>
              <linearGradient id="revenue-fill" x2="0" y2="1">
                <stop stop-color="var(--color-accent)" stop-opacity=".28"/>
                <stop offset="1" stop-color="var(--color-accent)" stop-opacity="0"/>
              </linearGradient>
            </defs>
            <path d="M0 0H100 M0 50H100 M0 100H100" fill="none" stroke="var(--color-border)" stroke-dasharray="4 4" vector-effect="non-scaling-stroke"/>
            <path v-if="points.length > 1" :d="`${line} V100 H0 Z`" fill="url(#revenue-fill)"/>
            <path :d="line" fill="none" stroke="var(--color-accent)" stroke-width="2.5" stroke-linecap="round" vector-effect="non-scaling-stroke"/>
          </svg>
          <svg class="pointer-events-none absolute inset-0 overflow-visible" aria-hidden="true">
            <circle :cx="`${points[selected].x}%`" :cy="`${points[selected].y}%`" r="5" class="fill-accent stroke-surface stroke-2 [filter:drop-shadow(0_1px_4px_color-mix(in_srgb,var(--color-ink)_18%,transparent))]" />
          </svg>
        </div>
        <div class="dates col-[2] flex justify-between gap-1 text-[.75rem] tabular-nums max-[420px]:text-[.68rem]">
          <span v-for="row in entries" :key="row.date" class="whitespace-nowrap">{{ shortDate(row.date) }}</span>
        </div>
      </div>
      <details class="trend-details border-t border-t-border-subtle pt-3 [&.trend-details_.entries]:mt-2.5
        [&.trend-details_.entries]:text-[.82rem]">
        <summary class="cursor-pointer text-accent text-[.82rem] font-medium">Lihat omzet per tanggal</summary>
        <ul class="entries list-none m-0 p-0 [&_li]:py-[.55rem] [&_li+li]:border-t [&_li+li]:border-t-border [&_li]:flex
          [&_li]:items-center [&_li]:justify-between [&_li]:gap-[.8rem] [&>.cash-entry]:grid
          [&>.cash-entry]:justify-items-start">
          <li v-for="row in entries" :key="row.date">
            <time :datetime="row.date">{{ date(row.date) }}</time>
            <strong>{{ rupiah(row.revenue_idr) }}</strong>
          </li>
        </ul>
      </details>
    </template>
  </section>
</template>
