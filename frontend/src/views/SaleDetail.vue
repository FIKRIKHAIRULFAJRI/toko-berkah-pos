<script setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import SaleReceiptDialog from '../components/SaleReceiptDialog.vue'
import { session } from '../session.js'

const route = useRoute()
const router = useRouter()
const initialNotice = computed(() => route.query.koreksi === '1'
  ? 'Koreksi tersimpan. Cocokkan kembali dana dengan total terbaru.'
  : route.query.tinjau === '1'
    ? 'Revisi atau status transaksi berubah. Tinjau ulang detail terbaru sebelum melanjutkan.'
    : '')

function close() {
  const back = window.history.state?.back
  if (typeof back === 'string' && !back.startsWith(`/transaksi/${route.params.id}/koreksi`)) {
    router.back()
    return
  }
  router.replace(session.value?.user?.role === 'CASHIER' ? '/transaksi/baru' : '/dashboard')
}
</script>

<template>
  <main class="sale-receipt-page page-width dashboard mx-auto w-[min(calc(100%_-_2rem),76rem)]">
    <SaleReceiptDialog :key="route.fullPath" :sale-id="route.params.id" :initial-notice="initialNotice" @close="close" />
  </main>
</template>
