<script setup>
import { computed, onMounted, ref } from 'vue'
import { CircleAlert, Info, PencilLine, X } from '@lucide/vue'
import SaleRecovery from './SaleRecovery.vue'
import { quantity, rupiah, unitName } from '../format.js'
import { saleMethods, saleStatuses } from '../sales.js'
import { session } from '../session.js'
import { storeInfo } from '../storeInfo.js'
import { useSaleDetail } from '../useSaleDetail.js'
import { useSaleOperation } from '../useSaleOperation.js'

const props = defineProps({
  saleId: { type: [String, Number], required: true },
  initialNotice: { type: String, default: '' },
})
const emit = defineEmits(['close'])
const dialog = ref(null)
const { sale, loading, error, missing, load } = useSaleDetail(props.saleId)
const notice = ref(props.initialNotice)
const formatTime = computed(() => new Intl.DateTimeFormat('id-ID', {
  dateStyle: 'medium', timeStyle: 'short', timeZone: session.value?.timezone ?? 'Asia/Jakarta',
}))
const transferPending = computed(() => sale.value?.method === 'TRANSFER' && sale.value.status === 'PENDING_CONFIRMATION')
const canCorrectTransfer = computed(() => transferPending.value && session.value?.user?.role === 'CASHIER')

const { recovering, saving, checking, retryReady, notFound, recoveryMessage, checkResult, retry, dismiss } = useSaleOperation({
  saleId: encodeURIComponent(props.saleId),
  async onSuccess(_result, operation) {
    notice.value = operation === 'SALE_UPDATE_ITEMS' ? 'Koreksi tersimpan. Cocokkan kembali dana dengan total terbaru.'
      : operation === 'SALE_CONFIRM_TRANSFER' ? 'Dana masuk dikonfirmasi.' : 'Pembatalan tersimpan.'
    await load()
  },
  async onError() {
    await load()
  },
})

const bannerBase = 'receipt-banner m-0 mb-3.5 flex w-full box-border items-start gap-2.5 rounded-xl border border-border-subtle bg-surface p-3 px-3.5 text-[.84rem] leading-normal wrap-anywhere text-ink shadow-[0_2px_10px_-4px_#17192324]'

function requestClose() {
  dialog.value?.close()
}

function backdropClick(event) {
  if (event.target === dialog.value && !saving.value) requestClose()
}

onMounted(() => dialog.value?.showModal())
</script>

<template>
  <dialog ref="dialog" class="sale-receipt-dialog receipt-dialog m-auto max-h-[calc(100dvh_-_2rem)] w-[min(26rem,calc(100%_-_2rem))] max-w-none
    overflow-hidden rounded-2xl border border-border-subtle bg-canvas-subtle p-0 text-ink shadow-[0_24px_60px_-20px_#17192355]
    open:flex open:flex-col print:m-0 print:max-h-none print:w-full print:overflow-visible print:rounded-none print:border-0 print:bg-white print:shadow-none"
    aria-labelledby="sale-receipt-dialog-title"
    @close="emit('close')" @cancel="saving && $event.preventDefault()" @click="backdropClick">
    <header class="flex flex-none items-center justify-between gap-3 border-b border-border-subtle bg-surface py-2 pl-4 pr-2.5 print:hidden">
      <h2 class="m-0 text-[.92rem] font-semibold text-ink" id="sale-receipt-dialog-title">Struk pembelian</h2>
      <button type="button" class="receipt-back inline-grid h-10 w-10 max-sm:h-11 max-sm:w-11 cursor-pointer place-items-center rounded-lg border border-action-red
        bg-action-red text-white hover:not-disabled:brightness-90 disabled:cursor-not-allowed disabled:opacity-60"
        aria-label="Tutup struk" title="Tutup struk" :disabled="saving" @click="requestClose">
        <X :size="18" :stroke-width="2.2" aria-hidden="true" />
      </button>
    </header>

    <div class="grid min-h-0 gap-0 overflow-y-auto overscroll-contain bg-canvas-subtle p-4 max-[420px]:p-3 print:overflow-visible print:bg-white print:p-0">
      <p v-if="loading" class="receipt-banner receipt-banner--quiet m-0 mb-3.5 flex w-full box-border items-start gap-2.5 rounded-xl
        border border-border-subtle bg-surface p-3 px-3.5 text-[.84rem] leading-normal text-ink-muted wrap-anywhere
        shadow-[0_2px_10px_-4px_#17192324] print:hidden" role="status">Memuat transaksi…</p>

      <div v-if="error" class="receipt-banner receipt-banner--error flex w-full box-border flex-col items-stretch gap-2.5 rounded-xl
        border border-action-red/25 bg-surface p-3 px-3.5 text-[.84rem] leading-normal text-ink wrap-anywhere shadow-[0_2px_10px_-4px_#17192324] print:hidden" role="alert">
        <p class="receipt-banner-line m-0 flex min-w-0 items-start gap-[.55rem] [&>svg]:mt-[.12rem] [&>svg]:flex-none [&>svg]:text-action-red">
          <CircleAlert :size="18" :stroke-width="2" aria-hidden="true" />
          <span>{{ error }}</span>
        </p>
        <button v-if="!missing" type="button" class="receipt-retry inline-flex min-h-[2.6rem] cursor-pointer items-center justify-center self-start
          rounded-lg border border-control-border bg-surface px-4 py-2.5 text-[.84rem] font-semibold text-ink hover:bg-surface-hover"
          @click="load">Coba lagi</button>
      </div>

      <p v-if="notice" role="status" :class="[bannerBase, 'receipt-banner--notice print:hidden']">
        <Info :size="18" :stroke-width="2" aria-hidden="true" class="mt-[.12rem] flex-none text-accent" />
        <span>{{ notice }}</span>
      </p>

      <SaleRecovery v-if="recovering" class="print:hidden" :saving="saving" :checking="checking" :message="recoveryMessage"
        :retry-ready="retryReady" :dismissible="notFound" @check="checkResult" @retry="retry" @dismiss="dismiss" />

      <article v-if="sale" class="receipt-paper mx-auto box-border w-full max-w-[20.5rem] border border-black/20 bg-white px-4 py-5
        font-mono text-[12px] leading-[1.45] text-black tabular-nums shadow-[0_4px_16px_-6px_rgba(0,0,0,0.2)]
        print:mx-0 print:max-w-none print:border-0 print:px-0 print:py-0 print:shadow-none"
        aria-labelledby="sale-detail-title">
        <header class="text-center">
          <p class="m-0 text-[15px] font-bold tracking-[0.06em] text-black" translate="no">{{ storeInfo.name }}</p>
          <p v-if="storeInfo.address" class="m-0 mt-1 text-[11px] leading-[1.4] text-black">{{ storeInfo.address }}</p>
          <p v-if="storeInfo.phone" class="m-0 mt-0.5 text-[11px] leading-[1.4] text-black">Telp: {{ storeInfo.phone }}</p>
        </header>

        <hr class="my-2.5 border-0 border-t border-dashed border-black" />

        <dl class="m-0 grid gap-0.5 text-[11.5px]">
          <div class="flex items-baseline justify-between gap-2">
            <dt class="flex-none text-black">No.</dt>
            <dd class="m-0 text-right font-bold text-black" id="sale-detail-title" tabindex="-1">{{ sale.sale_number ?? '-' }}</dd>
          </div>
          <div class="flex items-baseline justify-between gap-2">
            <dt class="flex-none text-black">Tanggal</dt>
            <dd class="m-0 text-right text-black"><time :datetime="sale.created_at">{{ formatTime.format(new Date(sale.created_at)) }}</time></dd>
          </div>
          <div class="flex items-baseline justify-between gap-2">
            <dt class="flex-none text-black">Kasir</dt>
            <dd class="m-0 min-w-0 text-right text-black wrap-anywhere">{{ sale.created_by_name || `Kasir #${sale.created_by}` }}</dd>
          </div>
          <div class="flex items-baseline justify-between gap-2">
            <dt class="flex-none text-black">Metode</dt>
            <dd class="m-0 text-right text-black">{{ saleMethods[sale.method] }}</dd>
          </div>
          <div class="flex items-baseline justify-between gap-2">
            <dt class="flex-none text-black">Status</dt>
            <dd class="m-0 text-right font-bold uppercase text-black">{{ saleStatuses[sale.status] }}</dd>
          </div>
        </dl>

        <hr class="my-2.5 border-0 border-t border-dashed border-black" />

        <section aria-label="Rincian pembelian">
          <ul v-if="sale.items?.length" class="m-0 grid list-none gap-2 p-0">
            <li v-for="line in sale.items" :key="line.id" class="grid gap-0.5">
              <div class="font-bold text-black wrap-anywhere">{{ line.product_name }}</div>
              <div class="flex items-baseline justify-between gap-2 text-[11.5px]">
                <span v-if="line.kind === 'THREAD' && line.weighed_kg" class="text-black">{{ quantity(line.quantity) }} {{ unitName(line.unit_label) }} · {{ quantity(line.weighed_kg) }} kg ({{ rupiah(line.unit_price_idr) }}/kg)</span>
                <span v-else-if="line.kind === 'THREAD'" class="text-black">{{ quantity(line.quantity) }} {{ unitName(line.unit_label) }}</span>
                <span v-else class="text-black">{{ quantity(line.quantity) }} {{ unitName(line.unit_label) }} x {{ rupiah(line.unit_price_idr) }}</span>
                <span class="flex-none font-bold text-black">{{ rupiah(line.subtotal_idr) }}</span>
              </div>
              <ul v-if="line.kind === 'THREAD' && line.stock_lines?.some(s => s.color_name)" class="m-0 grid list-none gap-0.5 pl-2 text-[11px] text-black">
                <li v-for="stock in line.stock_lines" :key="stock.stock_item_id">
                  - {{ stock.color_name }}: {{ quantity(stock.sale_quantity) }} {{ stock.base_unit }}
                </li>
              </ul>
            </li>
          </ul>
          <p v-else class="m-0 text-center text-[11.5px] text-black">Tidak ada item.</p>
        </section>

        <hr class="my-2.5 border-0 border-t border-dashed border-black" />

        <div class="flex items-baseline justify-between gap-2 text-[14px] font-bold text-black">
          <span>TOTAL</span>
          <span>{{ rupiah(sale.total_idr) }}</span>
        </div>

        <template v-if="transferPending">
          <hr class="my-2.5 border-0 border-t border-dashed border-black" />
          <p class="m-0 text-center text-[11px] font-bold uppercase text-black">Menunggu Konfirmasi Transfer</p>
        </template>

        <template v-if="sale.cancellation">
          <hr class="my-2.5 border-0 border-t border-dashed border-black" />
          <div class="grid gap-0.5 text-[11px] text-black">
            <p class="m-0 text-center font-bold uppercase">Transaksi Dibatalkan</p>
            <p class="m-0 text-center">
              <time :datetime="sale.cancelled_at">{{ formatTime.format(new Date(sale.cancelled_at)) }}</time>
              · {{ sale.cancellation.canceller_name }}
            </p>
            <p v-if="sale.cancellation.reason" class="m-0 text-center wrap-anywhere">Alasan: {{ sale.cancellation.reason }}</p>
          </div>
        </template>

        <hr class="my-2.5 border-0 border-t border-dashed border-black" />

        <footer class="text-center text-[11px] text-black">
          <p v-if="sale.status !== 'CANCELLED'" class="m-0 font-bold">Terima kasih telah berbelanja</p>
          <p class="m-0 mt-0.5">Simpan struk ini sebagai bukti pembayaran</p>
        </footer>
      </article>

      <section v-if="sale && !recovering && !loading && !error && !saving && canCorrectTransfer"
        class="receipt-actions mx-auto mt-3.5 flex w-full max-w-[20.5rem] flex-col gap-1.5 print:hidden" aria-label="Tindakan transaksi">
        <RouterLink class="receipt-correction inline-flex min-h-10 items-center justify-center gap-[.38rem] self-center
          rounded-[.4rem] px-2.5 py-1 text-[.84rem] font-medium leading-[1.4] text-accent underline underline-offset-4 hover:text-accent/80 hover:decoration-2"
          :to="`/transaksi/${sale.id}/koreksi`">
          <PencilLine :size="15" :stroke-width="2" aria-hidden="true" />Koreksi Pesanan
        </RouterLink>
      </section>
    </div>
  </dialog>
</template>
