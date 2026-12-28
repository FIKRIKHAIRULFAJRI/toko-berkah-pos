<script setup>
import { computed, nextTick, ref, watch } from 'vue'
import { Check, Pencil, X } from '@lucide/vue'
import SaleActionDialog from './SaleActionDialog.vue'
import { session } from '../session.js'
import { operationError, stateConflict, useSaleOperation } from '../useSaleOperation.js'

const props = defineProps({
  sale: { type: Object, required: true },
})
const emit = defineEmits(['changed'])
const activeAction = ref(null)
const actionError = ref('')
const shortages = ref([])
let trigger

const { pending, saving, checking, notFound, recoveryMessage, checkResult, submit, dismiss } = useSaleOperation({
  saleId: encodeURIComponent(props.sale.id),
  async onSuccess(_result, operation) {
    closeAction()
    emit('changed', {
      message: operation === 'SALE_CONFIRM_TRANSFER'
        ? `${props.sale.sale_number} berhasil dikonfirmasi.`
        : `${props.sale.sale_number} dibatalkan.`,
      tone: 'success',
    })
  },
  async onError(err) {
    if (stateConflict(err)) {
      closeAction()
      emit('changed', { message: 'Revisi atau status transaksi berubah. Antrean dimuat ulang.', tone: 'info' })
      return
    }
    actionError.value = err.code === 'BANK_REFERENCE_ALREADY_USED'
      ? 'Referensi ini sudah dipakai. Cek kembali dana yang masuk.'
      : operationError(err)
    shortages.value = err.context?.shortages ?? []
  },
})

const busy = computed(() => pending.value || saving.value)
const canCorrect = computed(() => session.value?.user?.role === 'CASHIER')

watch(saving, (value) => { if (!value && pending.value) closeAction() })

function openAction(event, operation) {
  if (busy.value) return
  trigger = event.currentTarget
  actionError.value = ''
  shortages.value = []
  activeAction.value = { operation, sale: props.sale }
}

function closeAction() {
  if (!activeAction.value) return
  activeAction.value = null
  nextTick(() => {
    if (trigger?.isConnected && !trigger.disabled) trigger.focus()
  })
}

function sendAction(body) {
  actionError.value = ''
  shortages.value = []
  return submit(activeAction.value.operation, body)
}
</script>

<template>
  <div class="transfer-actions grid justify-items-end gap-1">
    <div class="row-actions flex items-center justify-end gap-2 [&_button]:inline-grid [&_button]:place-items-center [&_button]:w-10 [&_button]:h-10 max-sm:[&_button]:w-11 max-sm:[&_button]:h-11 [&_button]:p-0 [.manager-shell_&_button.danger]:text-action-red [.manager-shell_&_button.danger:hover:not(:disabled)]:bg-action-red-soft">
      <RouterLink v-if="canCorrect && !busy" :to="`/transaksi/${sale.id}/koreksi`"
        class="inline-grid h-10 w-10 max-sm:h-11 max-sm:w-11 place-items-center rounded-lg border border-transparent bg-transparent text-accent transition-colors duration-150 hover:bg-surface-selected motion-reduce:transition-none"
        :aria-label="`Koreksi Pesanan ${sale.sale_number}`" title="Koreksi Pesanan">
        <Pencil :size="18" :stroke-width="2" aria-hidden="true" />
      </RouterLink>
      <button type="button" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary border border-transparent rounded-lg bg-transparent text-accent
        [&:hover:not(:disabled)]:bg-surface-selected" :disabled="busy"
        :aria-label="`Konfirmasi Transfer ${sale.sale_number}`" aria-haspopup="dialog" title="Konfirmasi Transfer"
        @click="openAction($event, 'SALE_CONFIRM_TRANSFER')">
        <Check :size="18" :stroke-width="2.2" aria-hidden="true" />
      </button>
      <button type="button" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 danger border border-transparent rounded-lg bg-transparent text-action-red
        [&:hover:not(:disabled)]:bg-action-red-soft" :disabled="busy"
        :aria-label="`Batalkan Transfer ${sale.sale_number}`" aria-haspopup="dialog" title="Batalkan Transfer"
        @click="openAction($event, 'SALE_CANCEL_PENDING_TRANSFER')">
        <X :size="18" :stroke-width="2.2" aria-hidden="true" />
      </button>
    </div>
    <template v-if="pending && !saving">
      <p v-if="recoveryMessage" class="m-0 text-[.8125rem] text-ink-muted text-left max-w-[16rem]">{{ recoveryMessage }}</p>
      <div class="flex flex-wrap items-center justify-end gap-3">
        <button type="button" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 text-accent text-[.76rem] font-medium
          underline bg-transparent border-0 p-0" :disabled="checking" @click="checkResult">{{ checking ? 'Memeriksa…' : 'Periksa hasil' }}</button>
        <button v-if="notFound" type="button" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 text-ink-muted text-[.76rem] font-medium
          underline bg-transparent border-0 p-0" :disabled="checking" @click="dismiss">Tutup &amp; coba lagi</button>
      </div>
    </template>
    <SaleActionDialog v-if="activeAction" :sale="activeAction.sale" :operation="activeAction.operation"
      :saving="saving" :error="actionError" :shortages="shortages" @submit="sendAction" @close="closeAction" />
  </div>
</template>
