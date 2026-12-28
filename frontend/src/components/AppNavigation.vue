<script setup>
import { session } from '../session.js'
import { badges } from '../notifications.js'
import { LayoutDashboard, ArrowLeftRight, History, Package, Boxes, ChartColumn, Users, ShoppingCart } from '@lucide/vue'

defineProps({ collapsed: Boolean })

const managerLinks = [
  ['/dashboard', 'Beranda', LayoutDashboard],
  ['/transaksi/transfer', 'Cek Transfer', ArrowLeftRight],
  ['/transaksi', 'Riwayat', History],
  ['/produk', 'Produk', Package],
  ['/stok', 'Stok', Boxes],
  ['/laporan', 'Laporan', ChartColumn],
  ['/akun', 'Akun', Users],
]

const cashierLinks = [
  ['/dashboard', 'Beranda', LayoutDashboard],
  ['/transaksi/baru', 'Kasir', ShoppingCart],
  ['/transaksi/transfer', 'Cek Transfer', ArrowLeftRight],
  ['/transaksi', 'Riwayat', History],
]

function currentSection(path, target) {
  if (target === '/dashboard') return path === '/dashboard' || path.startsWith('/dashboard/')
  if (target === '/transaksi') return path === '/transaksi' || /^\/transaksi\/\d+(\/|$)/.test(path)
  if (target === '/transaksi/transfer') return path === '/transaksi/transfer' || path.startsWith('/transaksi/transfer/')
  return path === target || path.startsWith(`${target}/`)
}

function badgeCount(path) {
  if (path === '/transaksi/transfer') return badges.pendingTransfers
  if (path === '/stok') return badges.outOfStock
  return 0
}
</script>

<template>
  <nav class="store-nav grid gap-1" aria-label="Menu utama">
    <RouterLink v-for="[path, label, icon] in (session.user.role === 'MANAGER' ? managerLinks : cashierLinks)" :key="path" :to="path"
      :aria-current="currentSection($route.path, path) ? 'location' : undefined"
      :aria-label="collapsed ? label : undefined"
      :title="collapsed ? (badgeCount(path) > 0 ? `${label} (${badgeCount(path)})` : label) : undefined"
      class="group relative flex items-center gap-3 min-h-11 py-2.5 px-3 rounded-lg text-[.875rem] font-medium text-ink-muted no-underline
        transition-colors duration-150 motion-reduce:transition-none
        hover:bg-surface-hover hover:text-ink aria-[current]:bg-accent aria-[current]:text-white aria-[current]:font-semibold
        aria-[current]:hover:bg-accent aria-[current]:hover:text-white"
      :class="collapsed ? 'lg:justify-center lg:px-0' : ''">
      <component :is="icon" class="flex-none" :size="18" :stroke-width="1.8" aria-hidden="true" />
      <span class="min-w-0 flex-1 truncate" :class="{ 'lg:hidden': collapsed }">{{ label }}</span>
      <span v-if="badgeCount(path) > 0"
        class="inline-flex min-w-5 items-center justify-center rounded-full px-1.5 py-0.5 text-[.72rem] font-semibold tabular-nums leading-none
          group-aria-[current]:bg-white/20 group-aria-[current]:text-white"
        :class="[path === '/stok' ? 'bg-action-red-soft text-action-red' : 'bg-status-pending-bg text-status-pending', { 'lg:hidden': collapsed }]"
        :aria-label="`${badgeCount(path)} perlu perhatian`">{{ badgeCount(path) > 99 ? '99+' : badgeCount(path) }}</span>
      <span v-if="collapsed && badgeCount(path) > 0"
        class="hidden lg:block absolute top-2 right-2.5 h-2 w-2 rounded-full ring-2 ring-surface group-aria-[current]:bg-white group-aria-[current]:ring-accent"
        :class="path === '/stok' ? 'bg-action-red' : 'bg-status-pending'"
        aria-hidden="true"></span>
    </RouterLink>
  </nav>
</template>
