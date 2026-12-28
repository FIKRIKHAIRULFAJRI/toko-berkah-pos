<script setup>
import { onMounted, ref, watch } from 'vue'
import { rupiah } from '../format.js'

const props = defineProps({
  saving: Boolean, checking: Boolean, retryReady: Boolean, dismissible: Boolean, message: String, total: String,
})
defineEmits(['check', 'retry', 'dismiss'])
const title = ref(null)
onMounted(() => title.value?.focus())
watch(() => props.saving, (busy) => { if (!busy) title.value?.focus() }, { flush: 'post' })
</script>

<template>
  <section class="panel stack bg-white border border-border rounded-xl p-4 wrap-anywhere mb-4 grid gap-3.5
    justify-items-start [&>.table-scroll]:w-full [&>.entries]:w-full [.manager-shell_&]:bg-surface
    [.manager-shell_&]:border [.manager-shell_&]:border-border-subtle [.manager-shell_&]:rounded-2xl
    [.manager-shell_&]:p-[clamp(16px,1.6vw,24px)] [.manager-shell_&]:shadow-card [.manager-shell_&]:mb-4
    [.manager-shell_&]:wrap-anywhere" aria-labelledby="sale-recovery" :aria-busy="saving">
    <h2 class="m-0 text-[1.1rem]" id="sale-recovery" ref="title" tabindex="-1">{{ saving ? 'Menyimpan transaksi…' : 'Hasil belum diketahui' }}</h2>
    <p class="m-0" v-if="total">Total permintaan: <strong>{{ rupiah(total) }}</strong></p>
    <p class="m-0" v-if="checking" role="status">Memeriksa hasil transaksi…</p>
    <p class="m-0" v-if="message" role="status">{{ message }}</p>
    <div class="form-row flex flex-wrap items-end gap-3 [&_label]:grid [&_label]:gap-2 [&_label]:min-w-0 [&_label]:max-w-full
      [&_.form-message]:flex-[0_0_100%] [dialog_&:has(>button)]:w-full [dialog_&:has(>button)]:justify-end
      [dialog_&:has(>button)]:gap-2">
      <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary border rounded-lg py-2.5
        px-4 font-semibold bg-surface text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" :disabled="saving || checking" @click="$emit('check')">Periksa hasil transaksi</button>
      <button v-if="retryReady" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary border border-primary rounded-lg
        py-2.5 px-4 font-semibold bg-primary text-white" :disabled="saving || checking" @click="$emit('retry')">Ulangi permintaan asli</button>
      <button v-if="dismissible" type="button" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary border rounded-lg
        py-2.5 px-4 font-semibold bg-surface text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" :disabled="saving || checking" @click="$emit('dismiss')">Tutup pemberitahuan</button>
    </div>
  </section>
</template>
