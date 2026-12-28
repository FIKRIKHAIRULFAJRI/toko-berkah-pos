import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import App from './App.vue'
import Login from './views/Login.vue'
import Dashboard from './views/Dashboard.vue'
import Products from './views/Products.vue'
import ProductDetail from './views/ProductDetail.vue'
import Stock from './views/Stock.vue'
import Accounts from './views/Accounts.vue'
import AccessDenied from './views/AccessDenied.vue'
import NewSale from './views/NewSale.vue'
import SaleDetail from './views/SaleDetail.vue'
import SaleCorrection from './views/SaleCorrection.vue'
import SalesList from './views/SalesList.vue'
import ReportSales from './views/ReportSales.vue'
import { refreshSession, session } from './session.js'
import './style.css'

const manager = { requiresAuth: true, manager: true }
const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/dashboard' },
    { path: '/login', component: Login },
    { path: '/dashboard', component: Dashboard, meta: { requiresAuth: true } },
    { path: '/produk', component: Products, meta: manager },
    { path: '/produk/:id', component: ProductDetail, meta: manager },
    { path: '/stok', component: Stock, meta: manager },
    { path: '/akun', component: Accounts, meta: manager },
    { path: '/laporan', component: ReportSales, meta: manager },
    { path: '/transaksi/baru', component: NewSale, meta: { requiresAuth: true, cashier: true } },
    { path: '/transaksi/transfer', component: SalesList, props: { queue: true }, meta: { requiresAuth: true } },
    { path: '/transaksi', component: SalesList, meta: { requiresAuth: true } },
    { path: '/transaksi/:id', component: SaleDetail, meta: { requiresAuth: true } },
    { path: '/transaksi/:id/koreksi', component: SaleCorrection, meta: { requiresAuth: true, cashier: true } },
    { path: '/akses-ditolak', component: AccessDenied, meta: { requiresAuth: true } },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})

router.beforeEach(async (to) => {
  if (!session.value) {
    try {
      await refreshSession()
    } catch {
      // Keep the login form available so the user can retry when the API is back.
    }
  }
  if (to.meta.requiresAuth && !session.value?.user) return '/login'
  if (to.meta.manager && session.value.user.role !== 'MANAGER') return '/akses-ditolak'
  if (to.meta.cashier && session.value.user.role !== 'CASHIER') return '/akses-ditolak?khusus=kasir'
  if (to.path === '/login' && session.value?.user) return '/dashboard'
})

// Prevent accidental pinch-zoom, Ctrl+wheel, and Ctrl +/- keyboard zoom on POS terminals.
window.addEventListener('wheel', (event) => {
  if (event.ctrlKey || event.metaKey) event.preventDefault()
}, { passive: false })
window.addEventListener('keydown', (event) => {
  if ((event.ctrlKey || event.metaKey) && ['+', '=', '-', '_', '0'].includes(event.key)) {
    event.preventDefault()
  }
})
for (const type of ['gesturestart', 'gesturechange', 'gestureend']) {
  window.addEventListener(type, (event) => event.preventDefault(), { passive: false })
}

createApp(App).use(router).mount('#app')
