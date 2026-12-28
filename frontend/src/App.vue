<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { PanelLeftClose, PanelLeftOpen } from '@lucide/vue'
import { errorMessage } from './api.js'
import { clearSession, logout, refreshSession, session } from './session.js'
import AppNavigation from './components/AppNavigation.vue'
import AccountMenu from './components/AccountMenu.vue'
import SaleReceiptDialog from './components/SaleReceiptDialog.vue'
import ToastHost from './components/ToastHost.vue'
import { startBadgePolling, stopBadgePolling } from './notifications.js'
import { closeReceipt, receiptRequest } from './receiptState.js'
import '@fontsource/poppins/latin-400.css'
import '@fontsource/poppins/latin-500.css'
import '@fontsource/poppins/latin-600.css'

const router = useRouter()
const logoutError = ref('')
const signingOut = ref(false)
const leavingShell = ref(false)
const usePageFade = ref(false)
const drawer = ref(null)
const menuButton = ref(null)
const drawerOpen = ref(false)
const sidebarStorageKey = 'pos:sidebar-collapsed'
const sidebarCollapsed = ref((() => {
  try {
    return localStorage.getItem(sidebarStorageKey) === '1'
  } catch {
    return false
  }
})())
const wideScreen = window.matchMedia('(min-width: 1024px)')

function toggleSidebar() {
  sidebarCollapsed.value = !sidebarCollapsed.value
  try {
    localStorage.setItem(sidebarStorageKey, sidebarCollapsed.value ? '1' : '0')
  } catch {
    // Ignore storage quota/privacy errors.
  }
}
const accountInitials = computed(() => {
  const user = session.value?.user
  const name = (user?.display_name || user?.username || '').trim()
  if (!name) return '?'
  const parts = name.split(/\s+/).filter(Boolean)
  return (parts.length > 1 ? parts[0][0] + parts[1][0] : parts[0].slice(0, 2)).toUpperCase()
})

function openMenu() {
  drawer.value.showModal()
  drawerOpen.value = true
}

function closeMenu() {
  drawer.value?.close()
}

function menuClosed() {
  drawerOpen.value = false
  menuButton.value?.focus()
}

function closeOnWideScreen(event) {
  if (event.matches) closeMenu()
}

const removeGuard = router.beforeEach((to, from) => {
  usePageFade.value = Boolean(to.meta.requiresAuth && from.meta.requiresAuth)
})

watch(() => router.currentRoute.value.path, () => {
  logoutError.value = ''
  closeMenu()
  drawerOpen.value = false
  closeReceipt({ restoreFocus: false })
}, { flush: 'pre' })
watch(() => session.value?.user?.id, (userId) => {
  if (userId) startBadgePolling({ immediate: router.currentRoute.value.path !== '/dashboard' })
  else stopBadgePolling()
}, { immediate: true })
onMounted(() => wideScreen.addEventListener('change', closeOnWideScreen))
onUnmounted(() => {
  removeGuard()
  wideScreen.removeEventListener('change', closeOnWideScreen)
  stopBadgePolling()
})

async function goToLogin() {
  clearSession()
  await router.replace('/login')
}

async function signOut() {
  if (signingOut.value) return
  signingOut.value = true
  logoutError.value = ''
  try {
    await logout({ clear: false })
    if (!window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      leavingShell.value = true
      await new Promise((resolve) => requestAnimationFrame(() => setTimeout(resolve, 160)))
    }
    clearSession()
    await router.replace('/login')
  } catch (err) {
    if (err.status === 401) {
      await goToLogin()
    } else if (err.code === 'CSRF_INVALID') {
      try {
        if (!(await refreshSession()).user) await goToLogin()
        else logoutError.value = 'Sesi diperbarui. Tekan Keluar lagi untuk melanjutkan.'
      } catch (refreshError) {
        logoutError.value = errorMessage(refreshError)
      }
    } else {
      logoutError.value = errorMessage(err)
    }
  } finally {
    leavingShell.value = false
    signingOut.value = false
    if (logoutError.value) closeMenu()
  }
}
</script>

<template>
  <div class="[&:is(.cashier-shell,.manager-shell)]:font-pos [&:is(.cashier-shell,.manager-shell)]:text-[.9rem]
    [&:is(.cashier-shell,.manager-shell)]:leading-[1.55] [&:is(.cashier-shell,.manager-shell)]:text-ink
    [&:is(.cashier-shell,.manager-shell)]:[--color-border:var(--color-border-subtle)]
    [&:is(.cashier-shell,.manager-shell)_:is(h1,h2,h3,strong)]:font-semibold
    [&:is(.cashier-shell,.manager-shell)_h1]:text-[clamp(1.5rem,2.2vw,1.9rem)]
    [&:is(.cashier-shell,.manager-shell)_h1]:tracking-[-.025em] [&:is(.cashier-shell,.manager-shell)_h1]:leading-[1.2]
    [&:is(.cashier-shell,.manager-shell)_h2]:text-[1rem] [&:is(.cashier-shell,.manager-shell)_h3]:text-[.92rem]
    [&:is(.cashier-shell,.manager-shell)_label]:font-medium [&:is(.cashier-shell,.manager-shell)_label]:text-[.82rem]
    [&:is(.cashier-shell,.manager-shell)_small]:text-[.78rem]
    [&:is(.cashier-shell,.manager-shell)_:is(input,select,textarea)]:font-[inherit]
    [&:is(.cashier-shell,.manager-shell)_:is(input:not([type='checkbox']):not([type='radio']):not([type='file']),select)]:min-h-11
    [&:is(.cashier-shell,.manager-shell)_:is(input:not([type='checkbox']):not([type='radio']):not([type='file']),select)]:border-control-border
    [&:is(.cashier-shell,.manager-shell)_:is(input:not([type='checkbox']):not([type='radio']):not([type='file']),select)]:rounded-lg
    [&:is(.cashier-shell,.manager-shell)_:is(input:not([type='checkbox']):not([type='radio']):not([type='file']),select)]:bg-white
    [&:is(.cashier-shell,.manager-shell)_:is(.primary,.secondary,.danger)]:rounded-lg
    [&:is(.cashier-shell,.manager-shell)_:is(.primary,.secondary,.danger)]:font-semibold
    [&.manager-shell_:is(.row-actions_button,.edit-stock)]:bg-transparent
    [&.manager-shell_:is(.row-actions_button,.edit-stock)]:border-transparent
    [&.manager-shell_:is(.row-actions_button,.edit-stock)]:text-accent
    [&.manager-shell_:is(.row-actions_button,.edit-stock):hover:not(:disabled)]:bg-surface-selected
    [&.manager-shell_:is(.row-actions_button,.edit-stock):hover:not(:disabled)]:shadow-none
    lg:[&.app-frame]:grid lg:[&.app-frame]:min-h-[100dvh] lg:[&.app-frame]:transition-[grid-template-columns] lg:[&.app-frame]:duration-200 lg:[&.app-frame]:ease-out motion-reduce:transition-none bg-canvas-subtle" :class="[
      { 'app-frame': $route.meta.requiresAuth && session?.user, 'manager-shell': $route.meta.requiresAuth && session?.user?.role === 'MANAGER', 'cashier-shell': $route.meta.requiresAuth && session?.user?.role === 'CASHIER', 'pos-shell-leaving': leavingShell },
      sidebarCollapsed ? 'lg:[&.app-frame]:grid-cols-[72px_minmax(0,1fr)]' : 'lg:[&.app-frame]:grid-cols-[244px_minmax(0,1fr)]',
    ]">
    <a v-if="$route.meta.requiresAuth && session?.user" class="skip-link absolute top-[-4rem] left-2 z-[20] bg-accent text-white rounded-lg py-2.5 px-3.5 font-semibold
      no-underline focus:top-2" href="#app-content">Lewati ke konten utama</a>
    <header v-if="$route.meta.requiresAuth && session?.user" class="topbar pos-sidebar-enter bg-surface border-b border-b-border-subtle lg:sticky lg:top-0 lg:z-[12] lg:h-[100dvh] lg:overflow-visible lg:flex
      lg:flex-col lg:py-6 lg:border-b-0 lg:border-e lg:border-e-border-subtle print:hidden"
      :class="sidebarCollapsed ? 'lg:px-2.5' : 'lg:px-4'">
      <div class="page-width topbar-inner w-[min(calc(100%_-_2rem),72rem)] mx-auto flex items-center justify-between gap-3
        min-h-[4.25rem] py-2.5 flex-nowrap lg:contents">
        <button ref="menuButton" type="button" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary menu-toggle border rounded-lg
          min-h-11 py-2 px-3.5 text-[.85rem] font-semibold whitespace-nowrap shrink-0 bg-surface text-ink border-control-border
          [&:hover:not(:disabled)]:bg-surface-hover lg:hidden max-lg:order-2"
          aria-controls="nav-drawer" :aria-expanded="drawerOpen" @click="openMenu">Menu utama</button>
        <div class="max-lg:contents lg:flex lg:items-center" :class="sidebarCollapsed ? 'lg:flex-col lg:gap-2.5' : 'lg:justify-between lg:gap-1'">
          <RouterLink to="/dashboard" translate="no" class="wordmark inline-flex items-center gap-2.5 min-w-0 no-underline font-semibold tracking-[-.02em] text-ink max-lg:order-1"
            :class="sidebarCollapsed ? 'lg:justify-center lg:px-0' : 'lg:px-2'"
            :title="sidebarCollapsed ? 'Toko Berkah POS' : undefined">
            <span class="bg-accent text-white rounded-lg py-[.5rem] px-[.58rem] text-[.82rem] font-semibold shrink-0" aria-hidden="true">TB</span>
            <span class="truncate" :class="{ 'lg:hidden': sidebarCollapsed }">Toko Berkah POS</span>
          </RouterLink>
          <button type="button" class="hidden lg:inline-grid size-9 flex-none cursor-pointer place-items-center rounded-lg border-0 bg-transparent text-ink-muted transition-colors duration-150 hover:bg-surface-hover hover:text-ink motion-reduce:transition-none"
            :aria-label="sidebarCollapsed ? 'Buka sidebar' : 'Tutup sidebar'"
            :aria-expanded="!sidebarCollapsed"
            :title="sidebarCollapsed ? 'Buka sidebar' : 'Tutup sidebar'"
            @click="toggleSidebar">
            <PanelLeftOpen v-if="sidebarCollapsed" :size="18" :stroke-width="1.8" aria-hidden="true" />
            <PanelLeftClose v-else :size="18" :stroke-width="1.8" aria-hidden="true" />
          </button>
        </div>
        <AccountMenu class="sidebar-account lg:[.cashier-shell_&]:grid-cols-1" :name="session.user.display_name" :initials="accountInitials"
          :role="session.user.role === 'MANAGER' ? 'Pengelola' : 'Kasir'" :busy="signingOut" :collapsed="sidebarCollapsed" @logout="signOut" />
      </div>
      <AppNavigation class="main-navigation hidden lg:grid lg:my-6 lg:min-h-0 lg:overflow-y-auto [scrollbar-width:none] [&::-webkit-scrollbar]:hidden" :collapsed="sidebarCollapsed" />
      <dialog class="open:flex open:flex-col [&_.drawer-account]:block [&_.drawer-account]:mt-auto [&_.drawer-account]:pt-4
        [&_.drawer-account]:border-t [&_.drawer-account]:border-t-border-subtle inset-y-0 left-0 right-auto m-0
        w-[min(288px,88vw)] h-[100dvh] max-h-none pt-4 px-4 pb-[max(1rem,env(safe-area-inset-bottom))] border-0 border-e border-e-border-subtle text-ink bg-surface overscroll-contain" id="nav-drawer" ref="drawer" aria-labelledby="nav-heading" @close="menuClosed">
        <div class="drawer-heading mb-4 flex items-center justify-between gap-2">
          <h2 class="m-0 text-[1.05rem] truncate" id="nav-heading" translate="no">Toko Berkah POS</h2>
          <button type="button" class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 secondary border rounded-lg min-h-11 py-2
            px-3.5 text-[.85rem] font-semibold whitespace-nowrap shrink-0 bg-surface text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" @click="closeMenu">Tutup</button>
        </div>
        <AppNavigation @click="closeMenu" />
        <AccountMenu v-if="drawerOpen" class="drawer-account" :name="session.user.display_name"
          :initials="accountInitials" :role="session.user.role === 'MANAGER' ? 'Pengelola' : 'Kasir'"
          :busy="signingOut" @logout="signOut" />
      </dialog>
    </header>
    <div id="app-content" class="app-content focus:outline-none [.cashier-shell_&]:bg-canvas-subtle [.cashier-shell_&]:min-h-[100svh] min-w-0
      lg:[&>.page-width]:w-[min(calc(100%_-_56px),75rem)] [.manager-shell_&]:bg-canvas-subtle
      [.manager-shell_&]:min-h-[100dvh] [.manager-shell_&>.page-width]:w-[min(calc(100%_-_32px),76rem)]
      lg:[.manager-shell_&>.page-width]:w-[min(calc(100%_-_56px),76rem)] print:bg-white" :class="{ 'print:hidden': !!receiptRequest, 'pos-content-enter': $route.meta.requiresAuth && session?.user && !usePageFade }" tabindex="-1">
      <p v-if="logoutError && $route.meta.requiresAuth" role="alert" class="m-0 page-width error text-action-red w-[min(calc(100%_-_2rem),72rem)] mx-auto">{{ logoutError }}</p>
      <RouterView v-slot="{ Component, route }">
        <Transition :name="usePageFade ? 'page-fade' : ''" mode="out-in">
          <component :is="Component" :key="route.path" />
        </Transition>
      </RouterView>
    </div>
    <SaleReceiptDialog v-if="receiptRequest" :key="receiptRequest.key" :sale-id="receiptRequest.id"
      :initial-notice="receiptRequest.notice" @close="closeReceipt" />
    <ToastHost class="print:hidden" />
  </div>
</template>
