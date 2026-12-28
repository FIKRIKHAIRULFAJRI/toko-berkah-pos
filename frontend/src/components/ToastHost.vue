<script setup>
import { CheckCircle2, CircleAlert, Info, X } from '@lucide/vue'
import { dismissToast, pauseToast, resumeToast, toasts } from '../notifications.js'

const icons = {
  success: CheckCircle2,
  error: CircleAlert,
  info: Info,
}

const tones = {
  success: 'bg-status-active-bg text-status-active',
  error: 'bg-action-red-soft text-action-red',
  info: 'bg-surface-selected text-accent',
}
</script>

<template>
  <TransitionGroup tag="div" name="toast"
    class="toast-host pointer-events-none fixed left-1/2 top-4 z-[60] grid w-[min(24rem,calc(100vw_-_2rem))] -translate-x-1/2 grid-cols-1 gap-3"
    aria-live="polite" aria-label="Notifikasi">
    <div v-for="toast in toasts" :key="toast.id"
      :role="toast.tone === 'error' ? 'alert' : 'status'"
      class="toast-item box-border pointer-events-auto flex w-fit max-w-full justify-self-center items-center gap-3 rounded-2xl border border-border-subtle
        bg-surface p-3 text-ink shadow-[0_4px_16px_rgba(13,13,65,0.06)] wrap-anywhere max-sm:w-full max-sm:justify-self-stretch"
      @mouseenter="pauseToast(toast.id)" @mouseleave="resumeToast(toast.id)"
      @focusin="pauseToast(toast.id)" @focusout="resumeToast(toast.id)">
      <span class="grid size-8 flex-none place-items-center rounded-lg" :class="tones[toast.tone] ?? tones.info">
        <component :is="icons[toast.tone] ?? Info" :size="18" :stroke-width="2" aria-hidden="true" />
      </span>
      <div class="min-w-0 flex-1">
        <p class="m-0 text-sm font-normal leading-5">{{ toast.message }}</p>
        <p v-if="toast.detail" class="m-0 mt-0.5 text-[13px] font-normal leading-5 text-ink-muted">{{ toast.detail }}</p>
      </div>
      <button type="button"
        class="inline-grid size-8 flex-none cursor-pointer place-items-center rounded-lg border border-action-red bg-action-red text-white
          transition-[filter,transform] duration-150 hover:brightness-90 active:translate-y-px focus-visible:outline-2 focus-visible:outline-offset-2
          focus-visible:outline-action-red motion-reduce:transition-none"
        aria-label="Tutup notifikasi" @click="dismissToast(toast.id)">
        <X :size="16" :stroke-width="2.2" aria-hidden="true" />
      </button>
    </div>
  </TransitionGroup>
</template>

<style scoped>
.toast-enter-active,
.toast-leave-active {
  transition: opacity 200ms cubic-bezier(0.22, 1, 0.36, 1), transform 200ms cubic-bezier(0.22, 1, 0.36, 1);
}

.toast-enter-from {
  opacity: 0;
  transform: translateY(-8px);
}

.toast-leave-to {
  opacity: 0;
  transform: scale(0.98);
}

.toast-move {
  transition: transform 200ms cubic-bezier(0.22, 1, 0.36, 1);
}

@media (prefers-reduced-motion: reduce) {
  .toast-enter-active,
  .toast-leave-active,
  .toast-move {
    transition: none;
  }
}
</style>
