<script setup>
import { ShieldAlert } from '@lucide/vue'
</script>

<template>
  <main class="page-width dashboard w-[min(calc(100%_-_2rem),72rem)] mx-auto py-[clamp(24px,4vw,48px)]">
    <section class="panel mx-auto grid max-w-[28rem] justify-items-center gap-3 rounded-2xl border border-border-subtle bg-surface p-[clamp(24px,3vw,36px)] text-center shadow-card">
      <span class="grid size-12 place-items-center rounded-xl bg-action-red-soft text-action-red" aria-hidden="true">
        <ShieldAlert :size="24" :stroke-width="1.8" />
      </span>
      <h1 class="m-0 text-[clamp(1.4rem,2.4vw,1.75rem)] tracking-[-.025em] leading-[1.2]">Akses Ditolak</h1>
      <p class="m-0 text-[.88rem] leading-relaxed text-ink-muted">
        Halaman ini hanya dapat dibuka oleh <strong>{{ $route.query.khusus === 'kasir' ? 'Kasir' : 'Pengelola' }}</strong>.
      </p>
      <RouterLink class="primary mt-2 inline-flex min-h-11 items-center justify-center rounded-lg border border-primary bg-primary px-5 py-2.5 text-[.875rem] font-semibold text-white no-underline" to="/dashboard">
        Kembali ke Beranda
      </RouterLink>
    </section>
  </main>
</template>
