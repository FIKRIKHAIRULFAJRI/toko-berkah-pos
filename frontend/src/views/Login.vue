<script setup>
import { nextTick, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ArrowLeft, Eye, EyeOff, KeyRound, LockKeyhole, UserRound } from '@lucide/vue'
import { errorMessage } from '../api.js'
import { prefetchDashboard } from '../dashboardState.js'
import { notify } from '../notifications.js'
import { login, resetPassword, session } from '../session.js'

const router = useRouter()
const mode = ref('login')
const username = ref('')
const password = ref('')
const showPassword = ref(false)
const recoveryPin = ref('')
const newPassword = ref('')
const showNewPassword = ref(false)
const confirmPassword = ref('')
const passwordInput = ref(null)
const resetUsernameInput = ref(null)
const pinInput = ref(null)
const newPasswordInput = ref(null)
const confirmPasswordInput = ref(null)
const busy = ref(false)
const leaving = ref(false)
const error = ref('')
const notice = ref('')

const inputClass = 'min-h-12 w-full min-w-0 rounded-lg border border-control-border bg-surface py-2.5 pe-3 ps-10.5 text-inherit caret-accent transition-[border-color,box-shadow] duration-150 placeholder:text-ink-muted placeholder:opacity-100 motion-reduce:transition-none'

async function switchMode(next) {
  if (busy.value) return
  mode.value = next
  error.value = ''
  showPassword.value = false
  showNewPassword.value = false
  if (next === 'reset') {
    notice.value = ''
    recoveryPin.value = ''
    newPassword.value = ''
    confirmPassword.value = ''
    await nextTick()
    if (username.value) pinInput.value?.focus()
    else resetUsernameInput.value?.focus()
  } else {
    password.value = ''
    await nextTick()
    passwordInput.value?.focus()
  }
}

async function submit() {
  if (busy.value) return
  busy.value = true
  error.value = ''
  notice.value = ''
  try {
    await login(username.value, password.value)
    await prefetchDashboard(session.value?.user?.id)
    if (!window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      leaving.value = true
      await new Promise((resolve) => requestAnimationFrame(() => setTimeout(resolve, 160)))
    }
    await router.replace('/dashboard')
  } catch (err) {
    error.value = err.code === 'INVALID_CREDENTIALS' ? 'Nama pengguna atau kata sandi salah. Periksa kembali lalu coba lagi.' : errorMessage(err)
  } finally {
    password.value = ''
    busy.value = false
    await nextTick()
    if (error.value) passwordInput.value?.focus()
  }
}

async function submitReset() {
  if (busy.value) return
  error.value = ''
  notice.value = ''
  const pin = recoveryPin.value.trim()
  if (!/^[0-9]{6}$/.test(pin)) {
    error.value = 'PIN pemulihan harus berupa 6 angka.'
    pinInput.value?.focus()
    return
  }
  const newPasswordBytes = new TextEncoder().encode(newPassword.value).length
  if (!newPassword.value.trim() || newPasswordBytes < 8 || newPasswordBytes > 72) {
    error.value = 'Kata sandi baru minimal 8 karakter dan maksimal 72 byte.'
    newPasswordInput.value?.focus()
    return
  }
  if (newPassword.value !== confirmPassword.value) {
    error.value = 'Konfirmasi kata sandi baru tidak sama. Periksa kembali kedua kolom.'
    confirmPasswordInput.value?.focus()
    return
  }
  busy.value = true
  try {
    await resetPassword(username.value, pin, newPassword.value)
    recoveryPin.value = ''
    newPassword.value = ''
    confirmPassword.value = ''
    showNewPassword.value = false
    mode.value = 'login'
    const msg = 'Kata sandi berhasil diperbarui. Silakan masuk dengan kata sandi baru.'
    notice.value = msg
    notify(msg, 'success')
    await nextTick()
    passwordInput.value?.focus()
  } catch (err) {
    if (err.code === 'INVALID_RECOVERY_PIN') {
      error.value = 'Nama pengguna atau PIN pemulihan salah, atau PIN belum diatur oleh Pengelola.'
    } else if (err.code === 'PIN_LOCKED') {
      error.value = err.message
    } else {
      error.value = errorMessage(err)
    }
    recoveryPin.value = ''
    await nextTick()
    pinInput.value?.focus()
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <main class="login-layout grid min-h-[100svh] place-items-center bg-canvas-subtle px-[max(clamp(16px,5vw,64px),env(safe-area-inset-left))] py-[max(clamp(16px,5vw,64px),env(safe-area-inset-top))] font-pos">
    <div class="login-frame grid w-[min(100%,60rem)] min-h-[33rem] grid-cols-2 overflow-hidden rounded-[28px] border border-border-subtle bg-surface shadow-[0_6px_24px_#1719230f] max-[641px]:min-h-0 max-[641px]:max-w-[27rem] max-[641px]:grid-cols-1 max-[641px]:rounded-[22px]" :class="{ 'pos-login-leaving': leaving }">
      <section class="login-card grid content-center p-[clamp(24px,4.5vw,56px)] text-left max-[641px]:p-6" aria-labelledby="login-title">
        <template v-if="mode === 'login'">
          <h1 class="m-0 text-balance text-[clamp(1.8rem,3.6vw,2.4rem)] font-semibold leading-[1.18] tracking-[-.035em] text-ink" id="login-title">Masuk</h1>
          <p class="m-0 mt-2 text-[.9rem] leading-relaxed text-ink-muted">Gunakan akun kasir atau pengelola Anda.</p>

          <p v-if="notice" class="m-0 mt-4 rounded-xl border border-status-active/25 bg-status-active-bg px-3.5 py-2.5 text-[.85rem] font-medium leading-relaxed text-status-active" role="status" aria-live="polite">{{ notice }}</p>

          <form class="mt-6 grid gap-4 text-left" @submit.prevent="submit">
            <div class="grid gap-1.5">
              <label class="text-[.875rem] font-medium text-ink" for="username">Nama pengguna</label>
              <div class="login-input relative [&:focus-within_svg]:text-accent">
                <UserRound class="pointer-events-none absolute start-3.5 top-1/2 -translate-y-1/2 text-ink-muted transition-colors duration-150 motion-reduce:transition-none" :size="18" aria-hidden="true" />
                <input :class="inputClass" id="username" v-model.trim="username" name="username" autocomplete="username" autocapitalize="none" autocorrect="off" spellcheck="false" placeholder="Masukkan nama" required :disabled="busy">
              </div>
            </div>

            <div class="grid gap-1.5">
              <label class="text-[.875rem] font-medium text-ink" for="password">Kata sandi</label>
              <div class="login-input relative [&:focus-within>.field-icon]:text-accent">
                <LockKeyhole class="field-icon pointer-events-none absolute start-3.5 top-1/2 -translate-y-1/2 text-ink-muted transition-colors duration-150 motion-reduce:transition-none" :size="18" aria-hidden="true" />
                <input :class="[inputClass, 'pe-12']" id="password" ref="passwordInput" v-model="password" name="password" :type="showPassword ? 'text' : 'password'" autocomplete="current-password" placeholder="Masukkan kata sandi" required :disabled="busy">
                <button type="button" class="absolute end-1 top-1/2 inline-flex h-10 w-10 -translate-y-1/2 cursor-pointer items-center justify-center rounded-md border-0 bg-transparent text-ink-muted transition-colors duration-150 hover:text-ink disabled:cursor-not-allowed disabled:opacity-50 motion-reduce:transition-none" :aria-label="showPassword ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'" :aria-pressed="showPassword" :disabled="busy" @click="showPassword = !showPassword">
                  <EyeOff v-if="showPassword" :size="18" aria-hidden="true" />
                  <Eye v-else :size="18" aria-hidden="true" />
                </button>
              </div>
              <div class="flex justify-end">
                <button type="button" class="-my-1 inline-flex min-h-9 cursor-pointer items-center rounded-md border-0 bg-transparent px-1 text-[.83rem] font-medium text-accent underline-offset-3 hover:underline disabled:cursor-not-allowed disabled:opacity-60" :disabled="busy" @click="switchMode('reset')">Lupa kata sandi?</button>
              </div>
            </div>

            <p v-if="error" class="m-0 rounded-xl border border-action-red/20 bg-status-cancelled-bg px-3.5 py-2.5 text-[.85rem] leading-relaxed text-action-red" role="alert" aria-live="polite">{{ error }}</p>

            <button class="primary mt-1 inline-flex min-h-12 w-full cursor-pointer items-center justify-center gap-2 rounded-lg border border-primary bg-primary px-4 py-2.5 font-semibold text-white transition-transform duration-150 active:not-disabled:translate-y-px disabled:cursor-not-allowed disabled:opacity-65 motion-reduce:transition-none" :disabled="busy" type="submit">
              <span v-if="busy" class="inline-block h-4 w-4 rounded-full border-2 border-current border-e-transparent animate-spin [animation-duration:.7s] motion-reduce:animate-none" aria-hidden="true"></span>
              {{ busy ? 'Sedang masuk…' : 'Masuk' }}
            </button>
          </form>
        </template>

        <template v-else>
          <button type="button" class="-ms-1.5 mb-2 inline-flex min-h-10 w-fit cursor-pointer items-center gap-1.5 rounded-md border-0 bg-transparent px-1.5 text-[.85rem] font-medium text-accent underline-offset-3 hover:bg-surface-hover hover:underline disabled:cursor-not-allowed disabled:opacity-60" :disabled="busy" @click="switchMode('login')">
            <ArrowLeft :size="16" aria-hidden="true" />Kembali ke Masuk
          </button>
          <h1 class="m-0 text-balance text-[clamp(1.6rem,3.2vw,2.1rem)] font-semibold leading-[1.2] tracking-[-.035em] text-ink" id="login-title">Lupa Kata Sandi</h1>
          <p class="m-0 mt-1.5 text-[.88rem] leading-relaxed text-ink-muted">Verifikasi dengan PIN Pemulihan (6 angka) akun Anda untuk membuat kata sandi baru.</p>

          <form class="mt-5 grid gap-3.5 text-left" @submit.prevent="submitReset">
            <div class="grid gap-1.5">
              <label class="text-[.85rem] font-medium text-ink" for="reset-username">Nama pengguna</label>
              <div class="login-input relative [&:focus-within_svg]:text-accent">
                <UserRound class="pointer-events-none absolute start-3.5 top-1/2 -translate-y-1/2 text-ink-muted transition-colors duration-150 motion-reduce:transition-none" :size="18" aria-hidden="true" />
                <input :class="inputClass" id="reset-username" ref="resetUsernameInput" v-model.trim="username" name="username" autocomplete="username" autocapitalize="none" autocorrect="off" spellcheck="false" placeholder="Masukkan nama" required :disabled="busy">
              </div>
            </div>

            <div class="grid gap-1.5">
              <label class="text-[.85rem] font-medium text-ink" for="reset-pin">PIN Pemulihan (6 angka)</label>
              <div class="login-input relative [&:focus-within_svg]:text-accent">
                <KeyRound class="pointer-events-none absolute start-3.5 top-1/2 -translate-y-1/2 text-ink-muted transition-colors duration-150 motion-reduce:transition-none" :size="18" aria-hidden="true" />
                <input :class="[inputClass, 'tabular-nums']" id="reset-pin" ref="pinInput" v-model.trim="recoveryPin" name="recovery_pin" type="password" inputmode="numeric" pattern="[0-9]{6}" minlength="6" maxlength="6" autocomplete="off" spellcheck="false" placeholder="Masukkan 6 angka PIN" required :disabled="busy">
              </div>
            </div>

            <div class="grid gap-1.5">
              <label class="text-[.85rem] font-medium text-ink" for="reset-password">Kata sandi baru</label>
              <div class="login-input relative [&:focus-within>.field-icon]:text-accent">
                <LockKeyhole class="field-icon pointer-events-none absolute start-3.5 top-1/2 -translate-y-1/2 text-ink-muted transition-colors duration-150 motion-reduce:transition-none" :size="18" aria-hidden="true" />
                <input :class="[inputClass, 'pe-12']" id="reset-password" ref="newPasswordInput" v-model="newPassword" name="new_password" :type="showNewPassword ? 'text' : 'password'" autocomplete="new-password" minlength="8" maxlength="72" placeholder="Minimal 8 karakter" required :disabled="busy">
                <button type="button" class="absolute end-1 top-1/2 inline-flex h-10 w-10 -translate-y-1/2 cursor-pointer items-center justify-center rounded-md border-0 bg-transparent text-ink-muted transition-colors duration-150 hover:text-ink disabled:cursor-not-allowed disabled:opacity-50 motion-reduce:transition-none" :aria-label="showNewPassword ? 'Sembunyikan kata sandi baru' : 'Tampilkan kata sandi baru'" :aria-pressed="showNewPassword" :disabled="busy" @click="showNewPassword = !showNewPassword">
                  <EyeOff v-if="showNewPassword" :size="18" aria-hidden="true" />
                  <Eye v-else :size="18" aria-hidden="true" />
                </button>
              </div>
            </div>

            <div class="grid gap-1.5">
              <label class="text-[.85rem] font-medium text-ink" for="reset-confirm">Konfirmasi kata sandi baru</label>
              <div class="login-input relative [&:focus-within_svg]:text-accent">
                <LockKeyhole class="pointer-events-none absolute start-3.5 top-1/2 -translate-y-1/2 text-ink-muted transition-colors duration-150 motion-reduce:transition-none" :size="18" aria-hidden="true" />
                <input :class="inputClass" id="reset-confirm" ref="confirmPasswordInput" v-model="confirmPassword" name="confirm_password" :type="showNewPassword ? 'text' : 'password'" autocomplete="new-password" maxlength="72" placeholder="Ulangi kata sandi baru" required :disabled="busy">
              </div>
            </div>

            <p v-if="error" class="m-0 rounded-xl border border-action-red/20 bg-status-cancelled-bg px-3.5 py-2.5 text-[.85rem] leading-relaxed text-action-red" role="alert" aria-live="polite">{{ error }}</p>

            <button class="primary mt-1 inline-flex min-h-12 w-full cursor-pointer items-center justify-center gap-2 rounded-lg border border-primary bg-primary px-4 py-2.5 font-semibold text-white transition-transform duration-150 active:not-disabled:translate-y-px disabled:cursor-not-allowed disabled:opacity-65 motion-reduce:transition-none" :disabled="busy" type="submit">
              <span v-if="busy" class="inline-block h-4 w-4 rounded-full border-2 border-current border-e-transparent animate-spin [animation-duration:.7s] motion-reduce:animate-none" aria-hidden="true"></span>
              {{ busy ? 'Menyimpan…' : 'Simpan kata sandi baru' }}
            </button>
            <p class="m-0 text-[.8rem] leading-relaxed text-ink-muted">Belum punya atau lupa PIN? Hubungi Pengelola toko untuk mereset kata sandi melalui menu <strong class="font-semibold text-ink">Akun</strong>.</p>
          </form>
        </template>
      </section>

      <aside class="login-intro grid content-center justify-items-center rounded-[36%_0_0_24%] bg-accent p-[clamp(24px,4.5vw,56px)] text-center text-white max-[641px]:row-[1] max-[641px]:rounded-none max-[641px]:px-5 max-[641px]:py-5">
        <svg class="login-mascot mb-5 h-auto w-[min(200px,100%)] max-[641px]:hidden" width="208" height="122" viewBox="0 0 208 122" aria-hidden="true">
          <g stroke="#192846" stroke-width="2.5" stroke-linejoin="round" stroke-linecap="round">
            <rect x="12" y="67" width="22" height="48" rx="10" fill="#91b9ec"/>
            <path d="M24 109l3-31q2-23 22-25l13 2q19 4 20 29l1 25z" fill="#ffca68"/>
            <path d="M47 56l6 13h11l-3-13 6 2 5 17 7 32H41l4-28-4-20z" fill="#508591"/>
            <path d="M46 45v10q6 11 16 2l-1-15" fill="#dd9c77"/>
            <path d="M34 30q1-21 21-21 20 0 20 22l4 8-5 2q-1 13-13 13-19 0-22-14z" fill="#ffd1ad"/>
            <path d="M36 42q-12-8-7-23 1-9 13-11 9-10 21-4 13-2 16 9 1 8-8 11-11 3-18-3-2 10-11 14l1 7z" fill="#293952"/>
            <path d="M68 32v2m-4 10q4 3 7 0" fill="none"/>
            <path d="M121 97h23l5 6h-35z" fill="#aac1dc"/>
            <path d="M130 80h8v17h-8z" fill="#bcd1e7"/>
            <path d="M117 40l50-4-5 44-50 4z" fill="#f8fbff"/>
            <path d="M122 45l39-3-4 32-39 3z" fill="#a6d4ef"/>
            <path d="M73 101l28-3 9 7-41 2z" fill="#dfebf7"/>
            <path d="M76 78l5 11 12-1q8 0 11 8l-8 1-4-3-14 3q-6 0-10-11z" fill="#ffd1ad"/>
            <path d="M44 79l8 18q2 6 9 5l21-3 5 3 8-1q-2-9-11-10l-19 2-6-18z" fill="#ffd1ad"/>
            <path d="M40 78l5-13q7-7 14 0l5 13-18 8z" fill="#ffca68"/>
            <rect x="161" y="91" width="36" height="16" rx="4" fill="#91b9ec"/>
            <path d="M167 94l-2-27 4 2 4-3 4 2 4-3 4 2 4-3 2 29z" fill="#fff8e8"/>
            <path d="M171 75l12-1m-12 7 13-1m-9 8 9-1" fill="none" stroke-width="1.8"/>
            <rect x="8" y="107" width="194" height="8" rx="4" fill="#fff6e7"/>
          </g>
        </svg>
        <h2 class="m-0 text-balance text-[clamp(1.8rem,3.6vw,2.4rem)] font-semibold leading-[1.2] tracking-[-.035em] max-[641px]:text-[1.25rem]" translate="no">Toko Berkah POS</h2>
        <p class="m-0 mt-3 text-white/90 max-[641px]:hidden">Penjualan dan stok dalam satu tempat.</p>
      </aside>
    </div>
  </main>
</template>
