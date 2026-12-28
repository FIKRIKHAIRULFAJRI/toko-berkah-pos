<script setup>
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { AlertTriangle, Info } from '@lucide/vue'
import { quantity, rupiah, unitName } from '../format.js'
import { debitRows } from '../sales.js'
import SaleShortages from './SaleShortages.vue'
import { session } from '../session.js'

const props = defineProps({
  sale: { type: Object, required: true },
  operation: { type: String, required: true },
  saving: Boolean,
  error: String,
  shortages: { type: Array, default: () => [] },
})
const emit = defineEmits(['submit', 'close'])
const dialog = ref(null)
const form = ref(null)
const localError = ref('')
const draft = reactive({ sender: '', bankName: '', accountOrPhone: '', reason: '' })
const confirmation = props.operation === 'SALE_CONFIRM_TRANSFER'
const canCorrect = computed(() => session.value?.user?.role === 'CASHIER')
const title = confirmation ? 'Konfirmasi Transfer' : 'Batalkan Transfer'
const debits = Array.isArray(props.sale.items) ? debitRows(props.sale) : []
const stockNames = new Map(debits.map((row) => [row.id, row.name]))
const reason = computed(() => draft.reason.trim())
const formatTime = computed(() => new Intl.DateTimeFormat('id-ID', {
  dateStyle: 'medium', timeStyle: 'short', timeZone: session.value?.timezone ?? 'Asia/Jakarta',
}))
const itemListText = computed(() => {
  if (Array.isArray(props.sale.items) && props.sale.items.length) {
    return props.sale.items.map((item) => `${item.product_name} (${quantity(item.quantity)} ${unitName(item.unit_label)})`).join(', ')
  }
  if (Array.isArray(props.sale.item_names) && props.sale.item_names.length) {
    return props.sale.item_names.join(', ')
  }
  return ''
})

const fieldInputClass = 'min-h-11 w-full min-w-0 rounded-lg border border-control-border bg-white px-3 py-2.5 font-normal text-ink placeholder:text-ink-muted placeholder:opacity-100'

function invalid(message, field) {
  localError.value = message
  form.value?.elements.namedItem(field)?.focus()
}

function submit() {
  if (props.saving) return
  localError.value = ''
  const body = { revision: props.sale.revision }
  if (confirmation) {
    if (!draft.sender.trim()) return invalid('Isi nama pengirim sesuai mutasi rekening.', 'sender')
    if (!draft.bankName.trim()) return invalid('Isi nama bank pengirim.', 'bankName')
    if (!draft.accountOrPhone.trim()) return invalid('Isi nomor rekening atau telepon pengirim.', 'accountOrPhone')
    body.sender_name = draft.sender.trim()
    body.bank_name = draft.bankName.trim()
    body.account_or_phone = draft.accountOrPhone.trim()
  } else {
    if (!reason.value) return invalid('Isi alasan pembatalan terlebih dahulu.', 'reason')
    body.reason = reason.value
  }
  emit('submit', body)
}

function backdropClick(event) {
  if (event.target === dialog.value && !props.saving) dialog.value?.close()
}

onMounted(async () => {
  dialog.value?.showModal()
  if (window.matchMedia?.('(pointer: fine)').matches) {
    await nextTick()
    form.value?.elements.namedItem(confirmation ? 'sender' : 'reason')?.focus()
  }
})
</script>

<template>
  <dialog ref="dialog" class="panel sale-dialog m-auto max-h-[calc(100dvh_-_2rem)] w-[min(34rem,calc(100%_-_2rem))] max-w-none overflow-auto overscroll-contain rounded-2xl border border-border-subtle bg-surface p-5 text-left font-[inherit] font-normal whitespace-normal wrap-anywhere text-ink shadow-card sm:p-6"
    aria-labelledby="sale-action-title" aria-describedby="sale-action-notice"
    @close="emit('close')" @cancel="saving && $event.preventDefault()" @click="backdropClick">
    <form ref="form" class="grid w-full gap-4" autocomplete="off" novalidate @submit.prevent="submit">
      <h2 class="m-0 text-balance text-[1.15rem] font-semibold tracking-[-.015em] text-ink" id="sale-action-title">{{ title }}</h2>

      <div class="action-record grid gap-2.5 rounded-xl border border-border-subtle bg-canvas-subtle p-3.5 text-[.85rem]">
        <div class="flex flex-wrap items-start justify-between gap-x-4 gap-y-2">
          <div class="min-w-0">
            <strong class="text-[.98rem] font-semibold text-ink">{{ sale.sale_number }}</strong>
            <small class="mt-0.5 block text-ink-muted">
              <time v-if="sale.created_at" :datetime="sale.created_at">{{ formatTime.format(new Date(sale.created_at)) }}</time>
              <template v-if="sale.created_at"> · </template>Revisi {{ sale.revision }}
            </small>
          </div>
          <div class="action-total ms-auto text-right tabular-nums">
            <small class="block text-ink-muted">Total tagihan</small>
            <strong class="text-[1.3rem] font-semibold text-ink">{{ rupiah(sale.total_idr) }}</strong>
          </div>
        </div>
        <div v-if="itemListText" class="border-t border-border-subtle pt-2 text-[.83rem] text-ink wrap-anywhere">
          <span class="text-ink-muted">Produk: </span><strong class="font-medium text-ink">{{ itemListText }}</strong>
        </div>
      </div>

      <template v-if="confirmation">
        <p id="sale-action-notice" class="m-0 flex items-start gap-2.5 rounded-xl border border-status-pending/20 bg-status-pending-bg px-3.5 py-2.5 text-[.83rem] leading-relaxed text-status-pending">
          <Info class="mt-0.5 flex-none" :size="16" aria-hidden="true" />
          <span>Pastikan dana sebesar <strong class="font-semibold">{{ rupiah(sale.total_idr) }}</strong> sudah masuk di mutasi rekening toko sebelum menyimpan. Stok akan langsung berkurang setelah dikonfirmasi.</span>
        </p>

        <div class="grid gap-1.5">
          <label class="text-[.875rem] font-medium text-ink" for="sale-action-sender">Nama pengirim <span class="text-action-red" aria-hidden="true">*</span></label>
          <input :class="fieldInputClass" id="sale-action-sender" v-model="draft.sender" name="sender" maxlength="160" placeholder="Sesuai nama di mutasi rekening" required :readonly="saving">
        </div>

        <div class="grid gap-1.5">
          <label class="text-[.875rem] font-medium text-ink" for="sale-action-bank">Nama bank <span class="text-action-red" aria-hidden="true">*</span></label>
          <input :class="fieldInputClass" id="sale-action-bank" v-model="draft.bankName" name="bankName" maxlength="160" placeholder="Contoh: BCA, BRI, Mandiri" required :readonly="saving">
        </div>

        <div class="grid gap-1.5">
          <label class="text-[.875rem] font-medium text-ink" for="sale-action-account">Nomor rekening/telepon <span class="text-action-red" aria-hidden="true">*</span></label>
          <input :class="[fieldInputClass, 'tabular-nums']" id="sale-action-account" v-model="draft.accountOrPhone" name="accountOrPhone" type="tel" inputmode="tel" spellcheck="false" maxlength="120" placeholder="Contoh: 1234567890" required :readonly="saving">
        </div>
      </template>

      <template v-else>
        <p id="sale-action-notice" class="m-0 flex items-start gap-2.5 rounded-xl border border-action-red/20 bg-status-cancelled-bg px-3.5 py-2.5 text-[.83rem] leading-relaxed text-action-red">
          <AlertTriangle class="mt-0.5 flex-none" :size="16" aria-hidden="true" />
          <span>Transfer ini akan dibatalkan dan tidak dapat dikonfirmasi lagi. Stok tidak berubah; jika dana terlanjur masuk, tangani pengembalian secara manual.</span>
        </p>

        <div class="grid gap-1.5">
          <label class="text-[.875rem] font-medium text-ink" for="sale-action-reason">Alasan pembatalan <span class="text-action-red" aria-hidden="true">*</span></label>
          <textarea :class="[fieldInputClass, 'min-h-22 resize-y leading-relaxed']" id="sale-action-reason" v-model="draft.reason" name="reason" rows="3" maxlength="500" placeholder="Contoh: Pembeli batal pesan atau salah nominal transfer" required :readonly="saving"></textarea>
        </div>
      </template>

      <p v-if="localError || error" class="m-0 rounded-xl border border-action-red/20 bg-status-cancelled-bg px-3.5 py-2.5 text-[.85rem] leading-relaxed text-action-red" role="alert" aria-live="polite">{{ localError || error }}</p>

      <SaleShortages :shortages="shortages" :stock-names="stockNames">
        <RouterLink v-if="canCorrect" class="text-accent" :to="`/transaksi/${sale.id}/koreksi`">Koreksi Pesanan</RouterLink>
      </SaleShortages>

      <div class="flex flex-wrap items-center justify-end gap-2.5 border-t border-border-subtle pt-3 max-[480px]:grid max-[480px]:grid-cols-2">
        <button type="button" class="min-h-11 cursor-pointer rounded-lg border border-action-red bg-action-red px-4 font-semibold text-white transition-[filter,transform] duration-150 hover:not-disabled:brightness-90 active:not-disabled:translate-y-px disabled:cursor-not-allowed disabled:opacity-65 motion-reduce:transition-none" :disabled="saving" @click="dialog.close()">Batal</button>

        <button type="submit" class="inline-flex min-h-11 cursor-pointer items-center justify-center gap-2 rounded-lg border border-primary bg-primary px-4 font-semibold text-white transition-[box-shadow,transform] duration-150 active:not-disabled:translate-y-px disabled:cursor-not-allowed disabled:opacity-65 motion-reduce:transition-none" :disabled="saving">
          <span v-if="saving" class="inline-block h-4 w-4 rounded-full border-2 border-current border-e-transparent animate-spin [animation-duration:.7s] motion-reduce:animate-none" aria-hidden="true"></span>
          {{ saving ? 'Menyimpan…' : 'Simpan' }}
        </button>
      </div>
    </form>
  </dialog>
</template>
