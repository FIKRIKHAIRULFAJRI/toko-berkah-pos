<script setup>
import { useRoute } from 'vue-router'
import { useSaleDetail } from '../useSaleDetail.js'
import NewSale from './NewSale.vue'

const id = useRoute().params.id
const { sale, loading, error, missing, load } = useSaleDetail(id)
</script>

<template>
  <NewSale v-if="sale?.method === 'TRANSFER' && sale.status === 'PENDING_CONFIRMATION'" :correction="sale" />
  <main v-else class="page-width dashboard stack w-[min(calc(100%_-_2rem),72rem)] mx-auto py-[2rem] grid gap-3.5
    justify-items-start [&>.table-scroll]:w-full [&>.entries]:w-full [.manager-shell_&]:py-[clamp(20px,3vw,36px)]">
    <RouterLink class="inline-flex min-h-10 items-center gap-1.5 text-[.88rem] font-medium text-accent no-underline hover:underline" to="/transaksi/transfer">← Kembali ke Cek Transfer</RouterLink>
    <h1 class="m-0 text-[clamp(1.5rem,3vw,2rem)] tracking-[-.035em] leading-[1.15]">Koreksi Pesanan</h1>
    <p class="m-0" v-if="loading" role="status">Memuat transaksi…</p>
    <p v-else-if="error" class="m-0 error text-action-red" role="alert">{{ error }}</p>
    <p class="m-0" v-else>Hanya Transfer yang masih menunggu konfirmasi yang bisa dikoreksi.</p>
    <button v-if="error && !missing" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary border rounded-lg py-2.5
      px-4 font-semibold bg-surface text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" @click="load">Coba lagi</button>
  </main>
</template>
