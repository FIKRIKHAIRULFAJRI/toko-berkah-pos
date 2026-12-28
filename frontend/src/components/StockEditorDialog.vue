<script setup>
import { computed, nextTick, onMounted, onUnmounted, reactive, ref } from 'vue'
import { decimal, managerError, quantity, useFormFeedback, useManagerApi } from '../manager.js'
import { positiveDecimal, scaledQuantity, sumDecimals } from '../cash.js'
import { session } from '../session.js'

const props = defineProps({ item: { type: Object, required: true }, initial: String })
const emit = defineEmits(['saved', 'closed'])
const id = props.item.id
const path = `/stock-items/${id}`
const key = `pos:stock:${session.value.user.id}:${id}`
const { request } = useManagerApi()
const dialog = ref(null)
const actions = { opening: 'Stok awal', receipts: 'Barang masuk', adjustments: 'Hasil hitung fisik' }
const hasInitialStock = props.item && props.item.quantity != null && props.item.base_unit != null
const initialAction = (item) => (props.initial === 'adjustments' ? 'adjustments'
  : item.can_set_opening && props.initial !== 'receipts' ? 'opening' : 'receipts')
const stock = ref(hasInitialStock ? { ...props.item } : null)
const reading = ref(false)
const readError = ref('')
const missing = ref(false)
const action = ref(hasInitialStock && !restorePending() ? initialAction(props.item) : '')
const draft = reactive({ count: '', reason: '', revision: '' })
const saving = ref(false)
const recount = ref(false)
const formElement = ref(null)
const countInput = ref(null)
const pending = ref(restorePending())
const { error: formError, fields, clear, fail } = useFormFeedback()
let activeRead
let disposed = false
let userSelectedAction = false

function restorePending() {
  try {
    const parsed = JSON.parse(sessionStorage.getItem(key))
    if (parsed && typeof parsed === 'object' && typeof parsed.action === 'string' && parsed.body && typeof parsed.requestKey === 'string') {
      return parsed
    }
    return null
  } catch {
    return null
  }
}

function remember(operation, completedKey) {
  pending.value = operation
  try {
    if (operation) sessionStorage.setItem(key, JSON.stringify(operation))
    else if (restorePending()?.requestKey === completedKey) sessionStorage.removeItem(key)
  } catch {
    // The operation can still be retried in memory.
  }
}

async function load() {
  activeRead?.abort()
  const controller = new AbortController()
  activeRead = controller
  reading.value = true
  readError.value = ''
  missing.value = false
  try {
    const result = await request(path, { signal: controller.signal })
    if (controller.signal.aborted) return null
    stock.value = result
    return result
  } catch (err) {
    if (controller.signal.aborted) return null
    missing.value = err.status === 404
    readError.value = missing.value ? 'Identitas stok tidak ditemukan.' : managerError(err)
    return null
  } finally {
    if (activeRead === controller) reading.value = false
  }
}

function submit() {
  if (saving.value || reading.value || readError.value || pending.value || recount.value) return
  const amount = decimal(draft.count)
  const reason = draft.reason.trim()
  if (action.value === 'receipts' && !/[1-9]/.test(amount)) {
    return fail('Jumlah stok masuk harus lebih dari nol.', formElement.value, [{ field: '/quantity' }])
  }
  if (action.value !== 'opening' && !reason) {
    return fail('Isi keterangan perubahan stok.', formElement.value, [{ field: '/reason' }])
  }
  const body = action.value === 'adjustments'
    ? { counted_quantity: amount, reason, expected_stock_revision: draft.revision }
    : { quantity: amount, ...(action.value === 'receipts' && reason ? { reason } : {}) }
  return save({ action: action.value, body, requestKey: crypto.randomUUID() })
}

async function save(operation) {
  if (saving.value) return
  const retrying = !!pending.value
  saving.value = true
  clear()
  remember(operation)
  try {
    const result = await request(`${path}/${operation.action}`, {
      method: 'POST', body: operation.body, requestKey: operation.requestKey, signal: AbortSignal.timeout(15000),
    })
    remember(null, operation.requestKey)
    if (disposed) return
    const label = props.item.color_name ? `${props.item.product_name} · ${props.item.color_name}` : props.item.product_name
    const total = result.quantity ?? preview.value ?? stock.value?.quantity
    const unitLabel = stock.value?.base_unit ?? ''
    const title = result.changed ? `${actions[operation.action]} disimpan` : 'Tidak ada perubahan stok'
    const detail = result.changed
      ? `${label} · Total Stok ${quantity(total)} ${unitLabel}`.trim()
      : `${label} · Jumlah fisik sama dengan stok`
    dialog.value.close()
    emit('saved', title, result.changed ? 'success' : 'info', detail)
  } catch (err) {
    const unknown = !err.status || err.status >= 500
    const needsRetry = unknown || (retrying && [401, 403].includes(err.status))
    if (!needsRetry) remember(null, operation.requestKey)
    if (disposed) return
    if (needsRetry) {
      if (!unknown) await fail(managerError(err))
      return
    }
    action.value = operation.action
    if (err.code === 'STOCK_REVISION_CONFLICT') {
      draft.count = ''
      draft.reason = operation.body.reason
      draft.revision = ''
      recount.value = true
      await fail('Stok berubah sejak penghitungan dimulai. Lihat stok terbaru, lalu hitung ulang stok fisik.')
      await load()
    } else if (['OPENING_ALREADY_SET', 'OPENING_NOT_ALLOWED'].includes(err.code)) {
      await selectAction('receipts')
      await fail(managerError(err))
      await load()
    } else {
      draft.count = operation.body.quantity ?? operation.body.counted_quantity
      draft.reason = operation.body.reason ?? ''
      draft.revision = operation.body.expected_stock_revision ?? ''
      saving.value = false
      await nextTick()
      await fail(managerError(err), formElement.value, err.fields)
    }
  } finally {
    saving.value = false
  }
}
async function beginCount() {
  const result = await load()
  if (!result) return
  draft.revision = result.stock_revision
  draft.count = ''
  recount.value = false
  clear()
  await nextTick()
  countInput.value?.focus()
}


const preview = computed(() => {
  const value = decimal(draft.count)
  const amount = positiveDecimal(value) ?? (/^0+(?:\.0+)?$/.test(value) ? '0' : null)
  if (!stock.value || !amount || (amount === '0' && action.value === 'receipts')) return null
  return action.value === 'receipts' ? sumDecimals([stock.value.quantity, amount]) : amount
})
const changeLabel = computed(() => {
  if (preview.value === null) return ''
  const before = stock.value.quantity
  const after = preview.value
  const delta = scaledQuantity(after) - scaledQuantity(before)
  if (delta === 0n) return 'tidak berubah'
  const increase = delta > 0n
  const amount = increase ? sumDecimals([after, `-${before}`]) : sumDecimals([before, `-${after}`])
  return `${increase ? 'bertambah' : 'berkurang'} ${quantity(amount)} ${stock.value.base_unit}`
})
async function selectAction(next, fromUser = false) {
  if (fromUser) userSelectedAction = true
  action.value = next
  clear()
  Object.assign(draft, { count: '', reason: '', revision: '' })
  recount.value = next === 'adjustments'
  if (recount.value) await beginCount()
}
async function initialize() {
  const result = await load()
  if (!result || pending.value) return
  const next = initialAction(result)
  if (!action.value || (!userSelectedAction && props.item.can_set_opening === undefined && next !== action.value) || (action.value === 'opening' && !result.can_set_opening)) {
    await selectAction(next)
  } else if (action.value === 'adjustments') {
    draft.revision = result.stock_revision
  }
}
onMounted(() => { dialog.value.showModal(); initialize() })
onUnmounted(() => { disposed = true; activeRead?.abort() })
</script>
<template>
  <dialog ref="dialog" class="panel stock-editor max-w-[min(30rem,calc(100%_-_2rem))] overflow-auto bg-surface border border-border-subtle
    p-[clamp(16px,1.6vw,24px)] shadow-card m-auto font-[inherit] text-ink rounded-2xl
    w-[min(30rem,calc(100%_-_2rem))] max-h-[90dvh] wrap-anywhere [&.stock-editor[open]]:grid
    [&.stock-editor[open]]:gap-4 [&.stock-editor>button]:justify-self-end [&.stock-editor_input]:w-full
    [&.stock-editor_select]:w-full" aria-labelledby="stock-editor-title" @cancel="saving && $event.preventDefault()" @close="emit('closed')">
    <h2 class="m-0 text-[1.1rem]" id="stock-editor-title">Kelola stok: {{ item.product_name }}<template v-if="item.color_name"> · {{ item.color_name }}</template></h2>
    <p class="m-0" v-if="stock">Total Stok saat ini: <strong>{{ quantity(stock.quantity) }} {{ stock.base_unit }}</strong></p>
    <p class="m-0 text-[.85rem] text-ink-muted" v-else-if="reading" role="status">Memuat Total Stok…</p>
    <div v-if="readError"><p role="alert" class="m-0 error text-action-red">{{ readError }}</p><button v-if="!missing" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary border rounded-lg py-2.5
      px-4 font-semibold bg-surface text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" @click="initialize">Coba lagi</button></div>
    <div v-if="pending && !saving"><p class="m-0" role="status">Hasil penyimpanan belum diketahui.</p><p v-if="formError" class="m-0 error text-action-red">{{ formError }}</p><button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary border border-primary rounded-lg
      py-2.5 px-4 font-semibold bg-primary text-white" @click="save(pending)">Ulangi permintaan yang sama</button></div>
    <template v-else-if="stock && action && !missing">
      <div class="sale-field grid gap-2 min-w-0 max-w-full">
        <label class="font-semibold" for="stock-action">Jenis pencatatan</label>
        <select class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" id="stock-action" :value="action" :disabled="saving || reading" @change="selectAction($event.target.value, true)">
          <option v-if="stock.can_set_opening" value="opening">Stok awal</option><option value="receipts">Barang masuk</option><option value="adjustments">Hasil hitung fisik</option>
        </select>
      </div>
      <template v-if="recount">
        <p v-if="formError" class="m-0 error text-action-red" role="alert">{{ formError }}</p>
        <div class="form-row flex flex-wrap items-end gap-3 [&_label]:grid [&_label]:gap-2 [&_label]:min-w-0 [&_label]:max-w-full
          [&_.form-message]:flex-[0_0_100%] [dialog_&:has(>button)]:w-full [dialog_&:has(>button)]:justify-end
          [dialog_&:has(>button)]:gap-2">
          <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 danger border rounded-lg py-2.5
            px-4 font-semibold bg-action-red text-white border-action-red
            [&:hover:not(:disabled)]:brightness-90" :disabled="reading || saving" @click="dialog.close()">Batal</button>
          <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary border rounded-lg py-2.5
            px-4 font-semibold bg-surface text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" :disabled="reading || saving" @click="beginCount">Muat Total Stok dan hitung ulang</button>
        </div>
      </template>
      <form v-else ref="formElement" autocomplete="off" class="action-form grid gap-4" @submit.prevent="submit">
        <div class="sale-field grid gap-2 min-w-0 max-w-full">
          <label class="font-semibold" for="stock-count">{{ action === 'adjustments' ? 'Jumlah fisik saat ini' : action === 'receipts' ? 'Jumlah barang datang' : 'Jumlah awal' }} ({{ stock.base_unit }})</label>
          <input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" id="stock-count" ref="countInput" v-model="draft.count" :name="action === 'adjustments' ? 'counted_quantity' : 'quantity'" inputmode="decimal" pattern="[0-9]+([,.][0-9]+)?" placeholder="Contoh: 10" :readonly="saving" required>
          <small v-if="fields.quantity || fields.counted_quantity" class="block mt-1 error text-action-red">{{ fields.quantity || fields.counted_quantity }}</small>
          <small class="block text-muted mt-1">Gunakan koma atau titik untuk desimal.</small>
        </div>
        <div v-if="action !== 'opening'" class="sale-field grid gap-2 min-w-0 max-w-full">
          <label class="font-semibold" for="stock-reason">Keterangan</label>
          <input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" id="stock-reason" v-model="draft.reason" name="reason" maxlength="500" :readonly="saving" required :placeholder="action === 'receipts' ? 'Misalnya: Kiriman dari pemasok' : 'Misalnya: 2 pcs rusak'">
          <small v-if="fields.reason" class="block mt-1 error text-action-red">{{ fields.reason }}</small>
        </div>
        <p v-if="preview !== null" class="m-0 preview bg-surface-selected border border-border py-2.5 px-3 rounded-lg tabular-nums" aria-live="polite">Total Stok: {{ quantity(stock.quantity) }} {{ stock.base_unit }} → <strong>{{ quantity(preview) }} {{ stock.base_unit }}</strong> ({{ changeLabel }})</p>
        <div class="form-row action-buttons flex flex-wrap items-end gap-3 pt-2 border-t border-border-subtle [&_label]:grid [&_label]:gap-2 [&_label]:min-w-0
          [&_label]:max-w-full [&_.form-message]:flex-[0_0_100%] [dialog_&:has(>button)]:w-full
          [dialog_&:has(>button)]:justify-end [dialog_&:has(>button)]:gap-2 max-[480px]:!grid max-[480px]:grid-cols-2">
          <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 danger min-h-11 border rounded-lg py-2.5
            px-4 font-semibold bg-action-red text-white border-action-red
            [&:hover:not(:disabled)]:brightness-90" type="button" :disabled="saving" @click="dialog.close()">Batal</button>
          <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary min-h-11 border border-primary rounded-lg
            py-2.5 px-4 font-semibold bg-primary text-white" :disabled="saving || reading || !!readError">{{ saving ? 'Menyimpan…' : 'Simpan' }}</button>
        </div>
        <p v-if="formError" class="m-0 error form-message text-action-red" role="alert">{{ formError }}</p>
      </form>
    </template>
    <button v-if="!stock || !action || missing || pending && !saving" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary border rounded-lg py-2.5
      px-4 font-semibold bg-surface text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" :disabled="saving" @click="dialog.close()">Tutup</button>
  </dialog>
</template>
