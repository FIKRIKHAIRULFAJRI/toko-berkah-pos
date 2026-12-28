<script setup>
import { onUnmounted, ref } from 'vue'

defineProps({ existing: String })
const emit = defineEmits(['change', 'busy'])
const preview = ref('')
const error = ref('')
let generation = 0

async function choose(event) {
  const input = event.target
  const file = input.files[0]
  const token = ++generation
  error.value = ''
  input.setCustomValidity('')
  URL.revokeObjectURL(preview.value)
  preview.value = ''
  emit('change', null)
  emit('busy', Boolean(file))
  if (!file) return
  let bitmap
  try {
    if (!['image/jpeg', 'image/png', 'image/webp'].includes(file.type) || file.size > 10 * 1024 * 1024) {
      throw new Error()
    }
    bitmap = await createImageBitmap(file)
    const scale = Math.min(1, 800 / Math.max(bitmap.width, bitmap.height))
    const canvas = document.createElement('canvas')
    canvas.width = Math.max(1, Math.round(bitmap.width * scale))
    canvas.height = Math.max(1, Math.round(bitmap.height * scale))
    const ctx = canvas.getContext('2d')
    ctx.fillStyle = '#fff'
    ctx.fillRect(0, 0, canvas.width, canvas.height)
    ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height)
    const blob = await new Promise(resolve => canvas.toBlob(resolve, 'image/jpeg', 0.85))
    if (!blob) throw new Error()
    if (token !== generation) return
    preview.value = URL.createObjectURL(blob)
    emit('change', blob)
  } catch {
    if (token !== generation) return
    error.value = 'Foto tidak dapat dibaca. Pilih JPG, PNG, atau WebP maksimal 10 MB.'
    input.setCustomValidity(error.value)
  } finally {
    bitmap?.close()
    if (token === generation) emit('busy', false)
  }
}

onUnmounted(() => { generation++; URL.revokeObjectURL(preview.value) })
</script>

<template>
  <label class="font-semibold grid gap-2">Foto produk (opsional)
    <img v-if="preview || existing" class="rounded-lg border border-solid border-border object-contain" :src="preview || existing" alt="Pratinjau foto produk" width="112" height="90">
    <input class="bg-white text-inherit border border-control-border rounded-lg py-2 px-2.5 min-w-0 max-w-full cursor-pointer text-[.85rem]
      file:mr-3 file:cursor-pointer file:rounded-md file:border-0 file:bg-surface-selected file:px-3 file:py-1.5 file:text-[.82rem] file:font-semibold file:text-accent hover:file:bg-accent/15" type="file" accept="image/jpeg,image/png,image/webp" @change="choose">
    <small class="block text-muted mt-[.1rem]">JPG, PNG, atau WebP hingga 10&nbsp;MB. Satu foto untuk semua warna produk.</small>
    <small v-if="error" class="block mt-1 error text-action-red" role="alert">{{ error }}</small>
  </label>
</template>
