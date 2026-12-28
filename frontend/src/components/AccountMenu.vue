<script setup>
import { onMounted, onUnmounted, ref, useId } from 'vue'
import { ChevronDown, LogOut } from '@lucide/vue'

defineProps({
  name: { type: String, required: true },
  initials: { type: String, required: true },
  role: { type: String, required: true },
  busy: Boolean,
  collapsed: Boolean,
})
const emit = defineEmits(['logout'])

const open = ref(false)
const root = ref(null)
const trigger = ref(null)
const panelId = `account-menu-${useId()}`

function toggle() {
  open.value = !open.value
}

function closeAndFocus() {
  if (!open.value) return
  open.value = false
  trigger.value?.focus()
}

function closeOnOutside(event) {
  if (open.value && !root.value?.contains(event.target)) open.value = false
}

function onKeydown(event) {
  if (event.key !== 'Escape' || !open.value) return
  event.preventDefault()
  event.stopPropagation()
  closeAndFocus()
}

onMounted(() => document.addEventListener('pointerdown', closeOnOutside))
onUnmounted(() => document.removeEventListener('pointerdown', closeOnOutside))
</script>

<template>
  <div ref="root" class="account account-menu relative flex items-center justify-between gap-3 wrap-anywhere
    max-lg:[.cashier-shell_&.sidebar-account]:hidden max-lg:[.manager-shell_&.sidebar-account]:hidden lg:order-[1]
    lg:mt-auto lg:border-t lg:border-t-border-subtle lg:pt-4 lg:grid lg:grid-cols-1 lg:justify-items-stretch
    [&_.account-trigger[aria-expanded='true']_.account-chevron]:rotate-180" @keydown="onKeydown">
    <button ref="trigger" type="button" class="account-trigger flex min-h-12 w-full cursor-pointer items-center gap-2.5 rounded-xl border-0 bg-transparent px-2 py-1.5 text-left text-ink transition-colors duration-150 disabled:cursor-not-allowed disabled:opacity-65 motion-reduce:transition-none"
      :class="collapsed ? 'lg:justify-center lg:px-0' : ''"
      :title="collapsed ? `${name} (${role})` : undefined"
      :aria-label="`Menu akun ${name}, ${role}`" :aria-expanded="open" :aria-controls="panelId" @click="toggle">
      <span class="account-avatar grid h-9 w-9 flex-none place-items-center rounded-lg bg-surface-selected text-[.78rem] font-semibold tracking-[.02em] text-accent" aria-hidden="true">{{ initials }}</span>
      <span class="account-trigger-identity grid min-w-0 flex-1" :class="{ 'lg:hidden': collapsed }">
        <span class="truncate text-[.85rem] font-semibold leading-[1.3] text-ink">{{ name }}</span>
        <span class="truncate text-[.74rem] font-medium leading-[1.25] text-ink-muted">{{ role }}</span>
      </span>
      <ChevronDown class="account-chevron flex-none text-ink-muted transition-transform duration-150 ease-out motion-reduce:transition-none" :class="{ 'lg:hidden': collapsed }" :size="16" :stroke-width="1.8" aria-hidden="true" />
    </button>

    <Transition enter-active-class="transition-[opacity,transform] duration-[120ms] ease-out motion-reduce:transition-none"
      leave-active-class="transition-[opacity,transform] duration-[120ms] ease-out motion-reduce:transition-none"
      enter-from-class="translate-y-1 opacity-0" leave-to-class="translate-y-1 opacity-0">
      <div v-if="open" :id="panelId" role="region" aria-label="Detail akun"
        class="account-panel absolute bottom-[calc(100%_+_8px)] left-0 z-[15] grid min-w-[13rem] max-w-[16rem] overflow-hidden rounded-xl border border-border-subtle bg-surface shadow-card wrap-anywhere"
        :class="collapsed ? 'lg:right-auto lg:w-56' : 'right-0 w-full'">
        <div class="account-card flex min-w-0 items-center gap-2.5 px-3 py-2.5">
          <span class="account-avatar grid h-8 w-8 flex-none place-items-center rounded-lg bg-surface-selected text-[.75rem] font-semibold tracking-[.02em] text-accent" aria-hidden="true">{{ initials }}</span>
          <div class="account-identity grid min-w-0 flex-1">
            <strong class="truncate text-[.84rem] font-semibold leading-tight text-ink">{{ name }}</strong>
            <small class="mt-0.5 block truncate text-[.74rem] font-normal text-ink-muted">{{ role }}</small>
          </div>
        </div>
        <div class="account-panel-actions border-t border-t-border-subtle p-1.5">
          <button type="button" class="account-logout flex min-h-10 w-full cursor-pointer items-center gap-2.5 rounded-lg border-0 bg-transparent px-2.5 py-2 text-left text-[.84rem] font-medium text-action-red transition-colors duration-150 hover:not-disabled:bg-action-red-soft disabled:cursor-not-allowed disabled:opacity-65 motion-reduce:transition-none"
            :disabled="busy" @click="emit('logout')">
            <span v-if="busy" class="inline-block h-4 w-4 flex-none rounded-full border-2 border-current border-e-transparent animate-spin [animation-duration:.7s] motion-reduce:animate-none" aria-hidden="true"></span>
            <LogOut v-else class="flex-none" :size="16" :stroke-width="1.8" aria-hidden="true" />
            <span>{{ busy ? 'Sedang keluar…' : 'Keluar' }}</span>
          </button>
        </div>
      </div>
    </Transition>
  </div>
</template>
