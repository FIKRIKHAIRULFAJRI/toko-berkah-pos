<script setup>
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import { Plus, Trash2 } from '@lucide/vue'
import { positiveDecimal } from '../cash.js'
import { quantity } from '../format.js'
import { managerError } from '../manager.js'
import ProductPhotoInput from './ProductPhotoInput.vue'

const props = defineProps({ request: { type: Function, required: true } })
const emit = defineEmits(['saved', 'closed'])
const dialog = ref(null)
const nameInput = ref(null)
const error = ref('')
const saving = ref(false)
const loading = ref(false)
const draft = ref(null)
const editId = ref('')
const product = ref(null)
const photo = ref(null)
const preparingPhoto = ref(false)
let sequence = 0
let openSequence = 0
let activeLoad

const editing = computed(() => Boolean(editId.value))
const unit = text => String(text ?? '').trim().replace(/^per\s+/i, '').trim()
const numberInput = value => quantity(value).replaceAll('.', '')
const methodRow = unitValue => ({
  key: ++sequence,
  id: unitValue?.id,
  label: unitValue?.label ?? '',
  price: unitValue ? numberInput(unitValue.price_idr) : '',
  active: unitValue?.is_active ?? true,
})
const colorRow = item => ({
  key: ++sequence,
  id: item?.id,
  label: item?.color_name ?? '',
  base: item?.base_unit ?? '',
  active: item?.is_active ?? true,
})
const usesColors = computed(() => draft.value?.pricingMode === 'WEIGHED' || (draft.value?.pricingMode === 'MANUAL' && draft.value?.hasColors))

const pricingModes = [
  { value: 'FIXED', label: 'Harga tetap' },
  { value: 'MANUAL', label: 'Harga eceran' },
  { value: 'WEIGHED', label: 'Ditimbang' },
]

watch(() => [draft.value?.pricingMode, draft.value?.hasColors], ([mode, hasColors]) => {
  if (!draft.value || editing.value) return
  if (mode === 'WEIGHED') {
    draft.value.base = 'pcs'
    if (draft.value.colors.length === 0) draft.value.colors.push(colorRow())
  } else if (mode === 'MANUAL') {
    if (!draft.value.base.trim()) draft.value.base = 'pcs'
    if (hasColors && draft.value.colors.length === 0) draft.value.colors.push(colorRow())
  }
})

async function addColor() {
  if (!draft.value) return
  const row = colorRow()
  draft.value.colors.push(row)
  await nextTick()
  dialog.value?.querySelector(`input[name="label-${row.key}"]`)?.focus()
}

async function open(productId = '') {
  const token = ++openSequence
  activeLoad?.abort()
  if (!dialog.value.open) dialog.value.showModal()
  editId.value = typeof productId === 'string' ? productId : ''
  photo.value = null
  preparingPhoto.value = false
  product.value = null
  error.value = ''
  saving.value = false
  loading.value = false
  draft.value = null
  if (!editId.value) {
    draft.value = { name: '', base: 'pcs', pricingMode: 'FIXED', hasColors: false, methods: [methodRow()], colors: [], stockItem: null, isActive: true }
    await nextTick()
    if (token === openSequence && dialog.value?.open) nameInput.value?.focus()
    return
  }
  const controller = new AbortController()
  activeLoad = controller
  loading.value = true
  try {
    const detail = await props.request(`/products/${editId.value}`, { signal: AbortSignal.any([controller.signal, AbortSignal.timeout(15000)]) })
    if (token !== openSequence || controller.signal.aborted || !dialog.value?.open) return
    product.value = detail
    if (detail.archived) {
      error.value = 'Produk ini sudah diarsipkan dan tidak dapat diubah.'
      return
    }
    const mode = detail.pricing_mode || (detail.kind === 'THREAD' ? 'WEIGHED' : 'FIXED')
    const colored = detail.kind === 'THREAD' && detail.stock_items.some(item => item.color_name)
    draft.value = {
      name: detail.name,
      pricingMode: mode,
      hasColors: mode === 'WEIGHED' ? true : colored,
      base: detail.stock_items[0]?.base_unit ?? 'pcs',
      methods: mode === 'FIXED'
        ? [methodRow(detail.sale_units.find(item => item.is_active) ?? detail.sale_units[0])]
        : [],
      colors: (mode === 'WEIGHED' || colored)
        ? (detail.stock_items.length ? detail.stock_items.map(colorRow) : [colorRow()])
        : [],
      stockItem: (mode === 'FIXED' || !colored) && detail.stock_items[0]
        ? { id: detail.stock_items[0].id, active: detail.stock_items[0].is_active }
        : null,
      isActive: detail.is_active,
    }
    await nextTick()
    if (token === openSequence && dialog.value?.open) nameInput.value?.focus()
  } catch (err) {
    if (token !== openSequence || controller.signal.aborted) return
    error.value = err.status === 404 ? 'Produk tidak ditemukan.' : managerError(err)
  } finally {
    if (token === openSequence) loading.value = false
  }
}
defineExpose({ open })

function close() {
  dialog.value?.close()
}
function closed() {
  openSequence++
  activeLoad?.abort()
  loading.value = false
  emit('closed')
}
onUnmounted(() => {
  openSequence++
  activeLoad?.abort()
})
function invalid(input, message) {
  error.value = message
  if (!input) return false
  input.setCustomValidity(message)
  input.reportValidity()
  input.setCustomValidity('')
  return false
}

function validate(form) {
  const data = draft.value
  if (!data.name.trim()) return invalid(nameInput.value ?? form.elements.name, 'Masukkan nama produk.')
  const base = data.pricingMode === 'WEIGHED' ? (data.base.trim() || 'pcs') : data.base.trim()
  if (!base) return invalid(form.elements.base, 'Masukkan satuan stok.')

  if (usesColors.value) {
    if (!data.colors.length) {
      error.value = 'Tambahkan minimal satu warna.'
      return false
    }
    const labels = new Set()
    for (const color of data.colors) {
      const label = color.label.trim()
      if (!label || labels.has(label.toLowerCase())) {
        return invalid(form.elements[`label-${color.key}`], 'Masukkan nama warna yang berbeda untuk setiap pilihan.')
      }
      labels.add(label.toLowerCase())
    }
    if (editing.value && data.isActive && !data.colors.some(color => color.active !== false)) {
      error.value = 'Tambahkan atau aktifkan minimal satu warna sebelum mengaktifkan produk.'
      return false
    }
    return true
  }

  if (editing.value && data.isActive && data.stockItem?.id && !data.stockItem.active) {
    error.value = 'Aktifkan satuan stok utama sebelum mengaktifkan produk.'
    return false
  }
  if (data.pricingMode === 'MANUAL') return true

  const method = data.methods[0]
  if (!positiveDecimal(method.price)) {
    return invalid(form.elements[`price-${method.key}`], 'Masukkan harga positif, maksimal 12 digit dan 6 desimal.')
  }
  if (editing.value && data.isActive && method.active === false) {
    error.value = 'Aktifkan metode penjualan sebelum mengaktifkan produk.'
    return false
  }
  return true
}

async function updateProduct(data) {
  const path = `/products/${editId.value}`
  const detail = product.value
  const name = data.name.trim()
  const initial = { name }
  if (!data.isActive) initial.is_active = false
  if (name !== detail.name || (!data.isActive && detail.is_active)) {
    await props.request(path, { method: 'PATCH', body: initial })
    detail.name = name
    if (initial.is_active === false) detail.is_active = false
  }
  const base = data.pricingMode === 'WEIGHED' ? (data.base.trim() || 'pcs') : data.base.trim()
  if (usesColors.value) {
    for (const color of data.colors.filter(item => !item.id)) {
      const created = await props.request(`${path}/stock-items`, { method: 'POST', body: {
        base_unit: base, color_name: color.label.trim(),
      } })
      color.id = created.id
      color.base = base
      color.active = true
    }
    const existingColors = data.colors.filter(item => item.id)
    for (const color of [...existingColors.filter(item => item.active !== false), ...existingColors.filter(item => item.active === false)]) {
      const body = { color_name: color.label.trim(), is_active: color.active !== false }
      if (base !== color.base) body.base_unit = base
      await props.request(`${path}/stock-items/${color.id}`, { method: 'PATCH', body })
      color.base = base
    }
  } else if (data.stockItem?.id) {
    await props.request(`${path}/stock-items/${data.stockItem.id}`, { method: 'PATCH', body: {
      base_unit: base, is_active: data.stockItem.active !== false,
    } })
  } else {
    const created = await props.request(`${path}/stock-items`, { method: 'POST', body: { base_unit: base } })
    data.stockItem = { id: created.id, active: true }
  }
  if (data.pricingMode === 'FIXED') {
    const existing = data.methods.filter(item => item.id)
    const saleUnitLabel = unit(base) || base
    for (const method of data.methods.filter(item => !item.id)) {
      const created = await props.request(`${path}/sale-units`, { method: 'POST', body: {
        label: saleUnitLabel,
        price_idr: positiveDecimal(method.price),
        stock_factor: '1',
      } })
      method.id = created.id
      method.active = true
    }
    for (const method of [...existing.filter(item => item.active !== false), ...existing.filter(item => item.active === false)]) {
      await props.request(`${path}/sale-units/${method.id}`, { method: 'PATCH', body: {
        label: saleUnitLabel,
        price_idr: positiveDecimal(method.price),
        stock_factor: '1',
        is_active: method.active !== false,
      } })
    }
  }
  if (data.isActive && !detail.is_active) {
    await props.request(path, { method: 'PATCH', body: { is_active: true } })
    detail.is_active = true
  }
}

async function save(event) {
  if (saving.value || preparingPhoto.value) return
  const form = event.currentTarget
  if (!validate(form)) return
  const data = draft.value
  saving.value = true
  error.value = ''
  if (editing.value) {
    try {
      await updateProduct(data)
      if (photo.value) await props.request(`/products/${editId.value}/photo`, { method: 'PUT', body: photo.value })
      dialog.value.close()
      emit('saved', 'Produk diperbarui', 'success', data.name.trim())
    } catch (err) {
      error.value = managerError(err)
    } finally {
      saving.value = false
    }
    return
  }
  let id
  let active = false
  try {
    const kind = data.pricingMode === 'FIXED' ? 'REGULAR' : 'THREAD'
    const product = await props.request('/products', {
      method: 'POST',
      body: { name: data.name.trim(), kind, pricing_mode: data.pricingMode },
    })
    id = product.id
    const path = `/products/${id}`
    const base = data.pricingMode === 'WEIGHED' ? 'pcs' : data.base.trim()
    const items = usesColors.value
      ? data.colors.map(color => ({ base_unit: base, color_name: color.label.trim() }))
      : [{ base_unit: base }]
    for (const body of items) await props.request(`${path}/stock-items`, { method: 'POST', body })
    if (data.pricingMode === 'FIXED') {
      const saleUnitLabel = unit(base) || base
      for (const method of data.methods) {
        await props.request(`${path}/sale-units`, { method: 'POST', body: {
          label: saleUnitLabel,
          price_idr: positiveDecimal(method.price),
          stock_factor: '1',
        } })
      }
    }
    if (photo.value) await props.request(`${path}/photo`, { method: 'PUT', body: photo.value })
    await props.request(path, { method: 'PATCH', body: { is_active: true } })
    active = true
  } catch (err) {
    error.value = managerError(err)
  } finally {
    saving.value = false
  }
  if (!id) return
  dialog.value.close()
  if (active) {
    emit('saved', 'Produk ditambahkan', 'success', `${data.name.trim()} · Isi stok awal di menu Stok`)
  } else {
    emit('saved', 'Konfigurasi produk belum lengkap', 'error',
      `${data.name.trim()}. ${error.value || 'Periksa data produk.'} Buka Edit produk untuk melengkapinya.`)
  }
}
</script>

<template>
  <dialog ref="dialog" class="panel create-dialog m-auto max-h-[90dvh] w-[min(32rem,calc(100%_-_2rem))] max-w-none
    overflow-hidden rounded-2xl border border-border-subtle bg-surface p-0 font-[inherit] text-ink shadow-card wrap-anywhere
    open:flex open:flex-col" aria-labelledby="create-title" @cancel="saving && $event.preventDefault()" @close="closed">
    <template v-if="loading">
      <header class="flex-none border-b border-border-subtle px-5 py-4 sm:px-6">
        <h2 class="m-0 text-[1.1rem]" id="create-title">Edit produk</h2>
      </header>
      <div class="min-h-0 flex-1 overflow-y-auto px-5 py-4 sm:px-6">
        <p class="m-0 text-[.88rem] text-ink-muted" role="status">Memuat data produk</p>
      </div>
      <footer class="flex-none flex items-center justify-end gap-2.5 border-t border-border-subtle bg-surface px-5 py-3.5 sm:px-6">
        <button type="button" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 danger min-h-11 border rounded-lg py-2.5
          px-4 font-semibold bg-action-red text-white border-action-red
          [&:hover:not(:disabled)]:brightness-90" @click="close">Batal</button>
      </footer>
    </template>
    <template v-else-if="editing && !draft">
      <header class="flex-none border-b border-border-subtle px-5 py-4 sm:px-6">
        <h2 class="m-0 text-[1.1rem]" id="create-title">{{ product?.archived ? 'Produk diarsipkan' : 'Edit produk' }}</h2>
      </header>
      <div class="min-h-0 flex-1 overflow-y-auto px-5 py-4 sm:px-6">
        <p v-if="error" role="alert" class="m-0 error text-action-red">{{ error }}</p>
      </div>
      <footer class="flex-none flex items-center justify-end gap-2.5 border-t border-border-subtle bg-surface px-5 py-3.5 sm:px-6">
        <button type="button" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary min-h-11 border rounded-lg py-2.5
          px-4 font-semibold bg-surface text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" @click="close">Tutup</button>
      </footer>
    </template>
    <form v-else-if="draft" class="flex min-h-0 flex-1 flex-col" autocomplete="off" @submit.prevent="save">
      <header class="flex-none border-b border-border-subtle px-5 py-4 sm:px-6">
        <h2 class="m-0 text-[1.1rem]" id="create-title">{{ editing ? 'Edit produk' : 'Tambah produk' }}</h2>
      </header>

      <div class="min-h-0 flex-1 overflow-y-auto overscroll-contain px-5 py-4 sm:px-6 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden">
        <fieldset :disabled="saving" class="inputs grid border-0 p-0 m-0 min-w-0 gap-4">
          <label class="font-semibold grid gap-2">Nama produk<input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" ref="nameInput" v-model.trim="draft.name" required maxlength="160" placeholder="Misalnya: Jarum Mesin Jahit"></label>
          <ProductPhotoInput :key="openSequence" :existing="product?.photo_url" @change="photo = $event" @busy="preparingPhoto = $event" />
          <div class="grid gap-2">
            <label class="font-semibold" for="product-pricing-mode">Penentuan harga</label>
            <select class="min-h-11 w-full min-w-0 rounded-lg border border-control-border bg-white px-3 py-2.5 text-inherit" id="product-pricing-mode" v-model="draft.pricingMode" name="pricing_mode" :disabled="editing">
              <option v-for="option in pricingModes" :key="option.value" :value="option.value">{{ option.label }}</option>
            </select>
            <p v-if="editing" class="m-0 hint text-ink-muted text-[.82rem]">Penentuan harga tidak dapat diubah setelah disimpan.</p>
          </div>

          <template v-if="draft.pricingMode === 'MANUAL'">
            <label class="font-semibold grid gap-2">Satuan stok<input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" v-model.trim="draft.base" name="base" required maxlength="80" placeholder="Misalnya: pcs"></label>
            <label v-if="!editing" class="check flex items-center gap-2.5 font-medium cursor-pointer select-none min-h-9">
              <input class="size-4.5 accent-accent rounded cursor-pointer shrink-0" type="checkbox" v-model="draft.hasColors">
              Produk ini memiliki pilihan warna
            </label>
            <label v-else-if="!draft.hasColors && draft.stockItem?.id" class="check flex items-center gap-2.5 font-medium cursor-pointer select-none min-h-9">
              <input class="size-4.5 accent-accent rounded cursor-pointer shrink-0" v-model="draft.stockItem.active" type="checkbox"> Satuan stok aktif
            </label>
          </template>

          <template v-else-if="draft.pricingMode === 'FIXED'">
            <label class="font-semibold grid gap-2">Satuan<input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" v-model.trim="draft.base" name="base" required maxlength="80" placeholder="Misalnya: pcs, lusin, pack"></label>
            <label v-if="editing && draft.stockItem?.id" class="check flex items-center gap-2.5 font-medium cursor-pointer select-none min-h-9">
              <input class="size-4.5 accent-accent rounded cursor-pointer shrink-0" v-model="draft.stockItem.active" type="checkbox"> Satuan stok aktif
            </label>
            <template v-for="(method, index) in draft.methods" :key="method.key">
              <label class="font-semibold grid gap-2">Harga per {{ unit(draft.base) || 'satuan' }} (Rp)<input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0 tabular-nums" v-model="method.price" :name="`price-${method.key}`" inputmode="decimal" required placeholder="Contoh: 15000"></label>
              <label v-if="method.id" class="check flex items-center gap-2.5 font-medium cursor-pointer select-none min-h-9">
                <input class="size-4.5 accent-accent rounded cursor-pointer shrink-0" v-model="method.active" type="checkbox" :aria-label="`Aktifkan satuan jual ${index + 1}`"> Aktif
              </label>
            </template>
            <p v-if="editing && product?.sale_units?.length > 1" class="m-0 hint text-ink-muted text-[.84rem]">Produk ini masih menyimpan {{ product.sale_units.length }} metode penjualan dari data lama. Form ini hanya mengubah satu metode; metode lainnya tidak berubah.</p>
          </template>

          <div v-if="usesColors" class="grid gap-2.5">
            <div class="flex items-center justify-between gap-2">
              <span class="text-[.84rem] font-semibold text-ink">Daftar warna</span>
              <span class="text-[.78rem] text-ink-muted tabular-nums">{{ draft.colors.length }} warna</span>
            </div>
            <div class="grid gap-2">
              <div v-for="(color, index) in draft.colors" :key="color.key" class="flex items-center gap-2">
                <input class="min-h-11 flex-1 min-w-0 rounded-lg border border-control-border bg-white px-3 py-2 text-inherit" v-model.trim="color.label" :name="`label-${color.key}`" :aria-label="`Nama warna ${index + 1}`" required maxlength="80" placeholder="Masukkan nama warna">
                <label v-if="color.id" class="check inline-flex items-center gap-1.5 font-medium cursor-pointer select-none min-h-11 px-1.5 text-[.84rem] shrink-0">
                  <input class="size-4.5 accent-accent rounded cursor-pointer shrink-0" v-model="color.active" type="checkbox" :aria-label="`Aktifkan warna ${color.label || index + 1}`"> Aktif
                </label>
                <button v-else-if="draft.colors.length > 1" type="button"
                  class="inline-grid size-11 flex-none cursor-pointer place-items-center rounded-lg border border-action-red/25 bg-action-red-soft text-action-red transition-colors duration-150 hover:not-disabled:bg-action-red hover:not-disabled:text-white disabled:cursor-not-allowed disabled:opacity-50 motion-reduce:transition-none"
                  :aria-label="`Hapus warna ${color.label || index + 1}`" title="Hapus warna" @click="draft.colors.splice(index, 1)">
                  <Trash2 :size="18" aria-hidden="true" />
                </button>
              </div>
            </div>
            <button type="button"
              class="inline-flex min-h-11 w-full cursor-pointer items-center justify-center gap-1.5 rounded-lg border border-dashed border-accent/45 bg-surface px-4 py-2 text-[.85rem] font-semibold text-accent transition-colors duration-150 hover:not-disabled:border-accent hover:not-disabled:bg-surface-selected disabled:cursor-not-allowed disabled:opacity-65 motion-reduce:transition-none"
              @click="addColor">
              <Plus :size="16" :stroke-width="2.2" aria-hidden="true" />Tambah warna
            </button>
          </div>
          <label class="font-semibold grid gap-2" v-if="editing">Status produk
            <select class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" v-model="draft.isActive" name="is_active">
              <option :value="true">Aktif</option>
              <option :value="false">Nonaktif</option>
            </select>
          </label>
        </fieldset>
        <p class="m-0 mt-4 text-[.82rem] leading-relaxed text-ink-muted" v-if="!editing">Stok awal produk adalah 0. Jumlah yang tersedia dicatat di halaman Stok.</p>
        <p v-if="error" role="alert" class="m-0 mt-3 rounded-xl border border-action-red/20 bg-status-cancelled-bg px-3.5 py-2.5 text-[.85rem] text-action-red">{{ error }}</p>
      </div>

      <footer class="buttons flex-none flex items-center gap-2.5 flex-wrap border-t border-border-subtle bg-surface px-5 py-3.5 sm:px-6 justify-end max-[480px]:grid max-[480px]:grid-cols-2">
        <button type="button" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 danger min-h-11 border rounded-lg py-2.5
          px-4 font-semibold bg-action-red text-white border-action-red
          [&:hover:not(:disabled)]:brightness-90" :disabled="saving" @click="close">Batal</button>
        <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary min-h-11 border border-primary rounded-lg
          py-2.5 px-4 font-semibold bg-primary text-white" :disabled="saving || preparingPhoto">{{ preparingPhoto ? 'Menyiapkan foto…' : saving ? 'Menyimpan…' : 'Simpan' }}</button>
      </footer>
    </form>
  </dialog>
</template>

