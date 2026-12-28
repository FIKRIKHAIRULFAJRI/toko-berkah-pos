<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { rupiah } from '../format.js'

const props = defineProps({
  value: { type: [Number, String], default: 0 },
  format: { type: String, default: 'number' },
  duration: { type: Number, default: 520 },
})

const el = ref(null)
const intFormat = new Intl.NumberFormat('id-ID')
const reducedMotion = () => Boolean(window.matchMedia?.('(prefers-reduced-motion: reduce)').matches)

function parseNumeric(val) {
  const num = Number(val ?? 0)
  return Number.isFinite(num) ? num : 0
}

const target = computed(() => parseNumeric(props.value))
const current = ref(0)
const hasEntered = ref(false)
let rafId = 0
let observer = null

function stopFrame() {
  if (rafId) {
    cancelAnimationFrame(rafId)
    rafId = 0
  }
}

function animateTo(nextVal, fromVal = current.value) {
  stopFrame()
  if (reducedMotion() || nextVal === fromVal) {
    current.value = nextVal
    return
  }
  const start = performance.now()
  const delta = nextVal - fromVal
  const duration = Math.max(150, props.duration)

  function step(now) {
    const progress = Math.min(1, (now - start) / duration)
    const eased = 1 - Math.pow(1 - progress, 3)
    current.value = Math.round(fromVal + delta * eased)
    if (progress < 1) {
      rafId = requestAnimationFrame(step)
    } else {
      current.value = nextVal
      rafId = 0
    }
  }
  rafId = requestAnimationFrame(step)
}

const formatted = computed(() => {
  const val = hasEntered.value || reducedMotion() ? current.value : 0
  if (props.format === 'rupiah') return rupiah(Math.round(val))
  return intFormat.format(Math.round(val))
})

watch(target, (nextVal) => {
  if (!hasEntered.value) return
  animateTo(nextVal, current.value)
})

onMounted(() => {
  if (reducedMotion() || typeof IntersectionObserver === 'undefined' || !el.value) {
    hasEntered.value = true
    current.value = target.value
    return
  }
  observer = new IntersectionObserver((entries) => {
    if (entries.some((entry) => entry.isIntersecting)) {
      hasEntered.value = true
      observer?.disconnect()
      observer = null
      animateTo(target.value, 0)
    }
  }, { threshold: 0.2 })
  observer.observe(el.value)
})

onUnmounted(() => {
  stopFrame()
  observer?.disconnect()
  observer = null
})
</script>

<template>
  <span ref="el" class="tabular-nums">{{ formatted }}</span>
</template>
