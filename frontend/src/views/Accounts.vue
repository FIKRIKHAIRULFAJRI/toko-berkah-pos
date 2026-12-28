<script setup>
import { computed, nextTick, onUnmounted, reactive, ref } from 'vue'
import { activeLabel, managerError, roles, useFormFeedback, useManagerApi, useRows } from '../manager.js'
import SearchEmptyState from '../components/SearchEmptyState.vue'
import { notify } from '../notifications.js'
import { session, refreshSession } from '../session.js'
import { CircleAlert, Pencil, Trash2, Plus, Search } from '@lucide/vue'

const { request, toLogin } = useManagerApi()
const { rows, loading, error, apply, reload, retry } = useRows(request, '/users')
const query = ref('')
const visibleRows = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return rows.value
  return rows.value.filter((user) =>
    [user.display_name, user.username, roles[user.role], activeLabel(user.is_active)]
      .some((value) => String(value ?? '').toLowerCase().includes(q)),
  )
})
const draft = reactive({ username: '', display_name: '', role: 'CASHIER', is_active: true, password: '', recovery_pin: '' })
const editing = ref(null)
const editor = ref(null)
const saving = ref(false)
const selected = ref(null)
const dialog = ref(null)
const usernameInput = ref(null)
const deleteError = ref('')
const { error: formError, fields, clear, fail } = useFormFeedback()
const formatTime = computed(() => new Intl.DateTimeFormat('id-ID', {
  dateStyle: 'medium', timeStyle: 'short', timeZone: session.value?.timezone ?? 'Asia/Jakarta',
}))
let editorTrigger
let deleteTrigger

async function openEditor(event, user = null) {
  editorTrigger = event.currentTarget
  editing.value = user
  Object.assign(draft, {
    username: user?.username ?? '', display_name: user?.display_name ?? '',
    role: user?.role ?? 'CASHIER', is_active: user?.is_active ?? true, password: '', recovery_pin: '',
  })
  clear()
  editor.value.showModal()
  await nextTick()
  usernameInput.value?.focus()
}

async function editorClosed() {
  editing.value = null
  draft.password = ''
  draft.recovery_pin = ''
  clear()
  await nextTick()
  if (editorTrigger?.isConnected) editorTrigger.focus()
  else document.getElementById('accounts-title')?.focus()
}

async function saveAccount(event) {
  if (saving.value) return
  const form = event.currentTarget
  clear()
  if (draft.password) {
    const pwBytes = new TextEncoder().encode(draft.password).length
    if (!draft.password.trim() || pwBytes < 8 || pwBytes > 72) {
      await fail('Kata sandi minimal 8 karakter dan maksimal 72 byte.', form, [{ field: '/password' }])
      return
    }
  }
  const pin = draft.recovery_pin.trim()
  if (pin && !/^[0-9]{6}$/.test(pin)) {
    await fail('PIN pemulihan harus berupa 6 angka.', form, [{ field: '/recovery_pin' }])
    return
  }
  saving.value = true
  try {
    const profile = { username: draft.username.trim(), display_name: draft.display_name.trim(), role: draft.role }
    const user = editing.value
    if (user) {
      const body = {
        ...profile,
        is_active: draft.is_active,
        ...(draft.password ? { password: draft.password } : {}),
        ...(pin ? { recovery_pin: pin } : {}),
      }
      await request(`/users/${user.id}`, { method: 'PUT', body })
      if (user.id === session.value?.user?.id) {
        if (!draft.is_active || draft.role !== user.role) {
          await toLogin()
          return
        }
        await refreshSession()
      }
      notify(`Akun ${profile.username} diperbarui.`, 'success')
    } else {
      await request('/users', {
        method: 'POST',
        body: { ...profile, password: draft.password, ...(pin ? { recovery_pin: pin } : {}) },
      })
      notify(`Akun ${profile.username} dibuat sebagai ${roles[profile.role]}.`, 'success')
    }
    await reload()
    editor.value?.close()
  } catch (err) {
    const issues = err.code === 'USERNAME_TAKEN' ? [{ field: '/username' }] : err.fields
    await fail(managerError(err), form, issues)
  } finally {
    saving.value = false
  }
}

async function confirmDelete(event, user) {
  deleteTrigger = event.currentTarget
  selected.value = user
  deleteError.value = ''
  await nextTick()
  dialog.value.showModal()
}

function restoreFocus() {
  if (deleteTrigger?.isConnected && !deleteTrigger.disabled) deleteTrigger.focus()
  else document.getElementById('accounts-title')?.focus()
}

async function removeAccount() {
  if (saving.value || !selected.value) return
  const user = selected.value
  const ownAccount = user.id === session.value.user.id
  saving.value = true
  deleteError.value = ''
  try {
    await request(`/users/${user.id}`, { method: 'DELETE' })
    dialog.value?.close()
    if (ownAccount) {
      await toLogin()
      return
    }
    notify(`Akun ${user.username} dihapus.`, 'success')
    await reload()
  } catch (err) {
    deleteError.value = managerError(err)
  } finally {
    saving.value = false
  }
}

apply()
onUnmounted(() => { draft.password = ''; draft.recovery_pin = '' })
</script>

<template>
  <main class="page-width dashboard accounts w-[min(calc(100%_-_2rem),72rem)] mx-auto py-[clamp(20px,3vw,36px)] @container
    wrap-anywhere [&.accounts_dialog]:[font:inherit]">
    <div class="dashboard-heading flex justify-between gap-2.5 flex-wrap [&_h1+p]:mt-[.6rem] [&_h1+p]:text-muted mb-5
      items-start [.manager-shell_&_h1+p:not(.status-line)]:mt-1.5
      [.manager-shell_&_h1+p:not(.status-line)]:text-ink-muted
      [.manager-shell_&_h1+p:not(.status-line)]:text-[.86rem] [.manager-shell_&_h1+p:not(.status-line)]:max-w-[75ch]">
      <div>
        <h1 class="m-0 text-[clamp(1.5rem,3vw,2rem)] tracking-[-.035em] leading-[1.15]" id="accounts-title" tabindex="-1">Akun pengguna</h1>
        <p class="m-0">Kelola akses kasir dan pengelola toko</p>
      </div>
      <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary add-account min-h-11 border border-primary
        rounded-lg py-2.5 px-4 font-semibold bg-primary text-white
        inline-flex items-center justify-center gap-1.5 max-sm:w-full" aria-haspopup="dialog" :disabled="saving" @click="openEditor($event)"><Plus :size="18" aria-hidden="true" />Tambah akun</button>
    </div>
    <dialog ref="editor" class="panel w-[min(32rem,calc(100%_-_2rem))] max-w-none max-h-[calc(100dvh_-_2rem)] overflow-auto bg-surface border
      border-border-subtle p-[clamp(16px,2vw,24px)] shadow-card wrap-anywhere m-auto font-[inherit] text-ink
      rounded-2xl" aria-labelledby="account-editor-title" @close="editorClosed" @cancel="saving && $event.preventDefault()">
      <h2 class="m-0 text-[1.1rem]" id="account-editor-title">{{ editing ? 'Edit akun' : 'Tambah akun' }}</h2>
      <p class="m-0 mt-1.5 text-[.86rem] text-ink-muted" v-if="!editing">Akun baru langsung aktif dan dapat masuk dengan kata sandi yang dibuat di sini.</p>
      <form autocomplete="off" class="account-form mt-4 grid grid-cols-1 gap-4 w-full [&.account-form_:is(input,select)]:w-full" @submit.prevent="saveAccount">
        <div class="sale-field grid gap-2 min-w-0 max-w-full">
          <label class="font-semibold" for="account-username">Nama pengguna</label>
          <input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" id="account-username" ref="usernameInput" :disabled="saving" v-model="draft.username" name="username" autocomplete="off" autocapitalize="none" spellcheck="false" maxlength="80" placeholder="Contoh: kasir_rina" required>
          <small v-if="fields.username" class="block mt-1 error text-action-red">{{ fields.username }}</small>
        </div>
        <div class="sale-field grid gap-2 min-w-0 max-w-full">
          <label class="font-semibold" for="account-display">Nama tampilan</label>
          <input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" id="account-display" :disabled="saving" v-model="draft.display_name" name="display_name" maxlength="120" placeholder="Contoh: Rina Putri" required>
          <small v-if="fields.display_name" class="block mt-1 error text-action-red">{{ fields.display_name }}</small>
        </div>
        <div class="sale-field grid gap-2 min-w-0 max-w-full">
          <label class="font-semibold" for="account-role">Peran</label>
          <select class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" id="account-role" :disabled="saving" v-model="draft.role" name="role"><option v-for="(label, role) in roles" :key="role" :value="role">{{ label }}</option></select>
        </div>
        <div v-if="editing" class="sale-field grid gap-2 min-w-0 max-w-full">
          <label class="font-semibold" for="account-active">Status akun</label>
          <select class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" id="account-active" :disabled="saving" v-model="draft.is_active"><option :value="true">Aktif</option><option :value="false">Nonaktif</option></select>
          <small class="block text-muted mt-1" v-if="!draft.is_active">Akun tidak dapat login. Semua sesi aktif akan diakhiri.</small>
        </div>
        <div class="sale-field grid gap-2 min-w-0 max-w-full">
          <label class="font-semibold" for="account-password">{{ editing ? 'Reset kata sandi (opsional)' : 'Kata sandi' }}</label>
          <input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" id="account-password" :disabled="saving" v-model="draft.password" name="password" type="password" autocomplete="new-password" minlength="8" maxlength="72" :required="!editing" :placeholder="editing ? 'Kosongkan bila tidak diganti' : 'Minimal 8 karakter'">
          <small v-if="fields.password" class="block mt-1 error text-action-red">{{ fields.password }}</small>
        </div>
        <div class="sale-field grid gap-2 min-w-0 max-w-full">
          <label class="font-semibold" for="account-pin">{{ editing ? 'PIN Pemulihan (opsional, 6 angka)' : 'PIN Pemulihan (6 angka)' }}</label>
          <input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0 tabular-nums" id="account-pin" :disabled="saving" v-model.trim="draft.recovery_pin" name="recovery_pin" type="password" inputmode="numeric" pattern="[0-9]{6}" minlength="6" maxlength="6" autocomplete="off" :required="!editing" :placeholder="editing ? (editing.has_recovery_pin ? 'Sudah diatur — isi 6 angka baru untuk mengganti' : 'Belum diatur — isi 6 angka') : 'Masukkan 6 angka PIN'">
          <small v-if="fields.recovery_pin" class="block mt-1 error text-action-red">{{ fields.recovery_pin }}</small>
          <small v-else class="block text-muted mt-[.1rem]">Dipakai pengguna untuk verifikasi Lupa Kata Sandi di halaman Masuk.</small>
        </div>
        <div class="form-row form-actions flex flex-wrap items-end justify-end gap-3 pt-2 border-t border-border-subtle w-full m-0 max-[480px]:!grid max-[480px]:grid-cols-2">
          <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 danger min-h-11 border rounded-lg py-2.5
            px-4 font-semibold bg-action-red text-white border-action-red
            [&:hover:not(:disabled)]:brightness-90" type="button" :disabled="saving" @click="editor.close()">Batal</button>
          <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary min-h-11 border border-primary rounded-lg
            py-2.5 px-4 font-semibold bg-primary text-white" :disabled="saving">{{ saving ? 'Menyimpan…' : 'Simpan' }}</button>
        </div>
        <p v-if="formError" class="m-0 error form-message text-action-red" role="alert">{{ formError }}</p>
      </form>
    </dialog>
    <section class="panel stack grid gap-3.5 justify-items-start [&>.table-scroll]:w-full [&>.entries]:w-full bg-surface
      border border-border-subtle rounded-2xl p-[clamp(16px,1.6vw,24px)] shadow-card mb-4 wrap-anywhere">
      <div class="form-row flex flex-wrap gap-3 w-full pb-4 border-b border-b-border-subtle items-end" role="search">
        <label class="font-semibold grid gap-2 flex-[0_1_26rem] w-full max-w-full @max-[621px]:basis-[100%]">Cari akun
          <span class="search-field grid items-center relative [&.search-field_svg]:absolute [&.search-field_svg]:left-3
            [&.search-field_svg]:text-ink-muted [&.search-field_svg]:pointer-events-none [&.search-field_input]:w-full
            [&.search-field_input]:pl-9.5">
            <Search :size="18" aria-hidden="true" />
            <input class="bg-white text-inherit border border-control-border rounded-lg py-2.5 px-3 min-w-0" v-model="query" type="search" maxlength="160" placeholder="Cari nama, username, atau peran">
          </span>
        </label>
      </div>
      <div v-if="visibleRows.length" class="table-scroll accounts-table w-full overflow-x-auto [&.accounts-table_.account-role]:font-medium
        [&.accounts-table_thead_.account-action]:text-right [&.accounts-table_tbody_.account-action]:text-right
        @max-[641px]:block @max-[641px]:[&.accounts-table_tbody]:block @max-[641px]:[&.accounts-table_thead]:absolute
        @max-[641px]:[&.accounts-table_thead]:w-0.25 @max-[641px]:[&.accounts-table_thead]:h-0.25
        @max-[641px]:[&.accounts-table_thead]:overflow-hidden
        @max-[641px]:[&.accounts-table_thead]:[clip-path:inset(50%)] @max-[641px]:[&.accounts-table_tbody_tr]:grid
        @max-[641px]:[&.accounts-table_tbody_tr]:grid-cols-[minmax(0,1fr)_auto]
        @max-[641px]:[&.accounts-table_tbody_tr]:gap-y-1 @max-[641px]:[&.accounts-table_tbody_tr]:gap-x-3
        @max-[641px]:[&.accounts-table_tbody_tr]:py-3 @max-[641px]:[&.accounts-table_tbody_tr]:border-b
        @max-[641px]:[&.accounts-table_tbody_tr]:border-b-border-subtle
        @max-[641px]:[&.accounts-table_tbody_tr:last-child]:border-b-0
        @max-[641px]:[&.accounts-table_tbody_:is(th,td)]:p-0 @max-[641px]:[&.accounts-table_tbody_:is(th,td)]:border-0
        @max-[641px]:[&.accounts-table_tbody_.account-action]:col-[2]
        @max-[641px]:[&.accounts-table_tbody_.account-action]:row-[2]
        @max-[641px]:[&.accounts-table_tbody_.account-action]:justify-self-end" tabindex="0" role="region" aria-label="Tabel akun">
        <table class="w-full border-collapse text-left">
          <thead class="bg-canvas-subtle text-ink-muted text-[.8125rem]"><tr><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Akun</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Peran</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Status</th><th class="py-3 px-4 border-b border-b-border-subtle align-middle" scope="col">Dibuat</th><th scope="col" class="py-3 px-4 border-b border-b-border-subtle align-middle account-action">Aksi</th></tr></thead>
          <tbody>
            <tr v-for="user in visibleRows" :key="user.id">
              <th scope="row" class="py-3 px-4 border-b border-b-border-subtle align-middle account-name @max-[641px]:col-[1] @max-[641px]:row-[1]">
                {{ user.display_name }}
                <small class="block text-muted mt-1">{{ user.username }} · <span :class="user.has_recovery_pin ? 'text-status-active' : 'text-status-pending'">{{ user.has_recovery_pin ? 'PIN pemulihan aktif' : 'PIN belum diatur' }}</span></small>
              </th>
               <td class="py-3 px-4 border-b border-b-border-subtle align-middle account-role @max-[641px]:col-[1] @max-[641px]:row-[2]"><span class="mobile-label hidden @max-[641px]:inline @max-[641px]:text-ink-muted @max-[641px]:font-normal">Peran: </span>{{ roles[user.role] }}</td>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle account-status @max-[641px]:col-[2] @max-[641px]:row-[1]
                @max-[641px]:justify-self-end"><span class="status-chip inline-flex items-center gap-1.5 py-[.22rem] px-[.6rem] rounded-full bg-surface-hover
                text-ink-muted text-[.78rem] font-medium leading-[1.5] whitespace-nowrap before:content-[''] before:w-1.5
                before:h-1.5 before:rounded-full before:bg-current before:flex-none
                [&[data-tone='active']]:bg-status-active-bg [&[data-tone='active']]:text-status-active
                [&[data-tone='active']::before]:bg-status-active-bright [&[data-tone='inactive']]:bg-status-inactive-bg
                [&[data-tone='inactive']]:text-status-inactive [&[data-tone='pending']]:bg-status-pending-bg
                [&[data-tone='pending']]:text-status-pending" :data-tone="user.is_active ? 'active' : 'inactive'">{{ activeLabel(user.is_active) }}</span></td>
               <td class="py-3 px-4 border-b border-b-border-subtle align-middle account-created @max-[641px]:col-span-full
                 @max-[641px]:row-[3] @max-[641px]:text-ink-muted @max-[641px]:text-[.875rem]"><span class="mobile-label hidden @max-[641px]:inline @max-[641px]:text-ink-muted @max-[641px]:font-normal">Dibuat: </span><time :datetime="user.created_at">{{ formatTime.format(new Date(user.created_at)) }}</time></td>
              <td class="py-3 px-4 border-b border-b-border-subtle align-middle account-action"><div class="row-actions [.manager-shell_&]:flex [.manager-shell_&]:gap-2 [.manager-shell_&]:justify-end
                [.manager-shell_&_:is(button,a)]:inline-grid [.manager-shell_&_:is(button,a)]:place-items-center
                [.manager-shell_&_:is(button,a)]:w-10 [.manager-shell_&_:is(button,a)]:h-10
                max-sm:[.manager-shell_&_:is(button,a)]:w-11 max-sm:[.manager-shell_&_:is(button,a)]:h-11
                [.manager-shell_&_:is(button,a)]:p-0 [.manager-shell_&_button.danger]:text-action-red
                [.manager-shell_&_button.danger:hover:not(:disabled)]:bg-action-red-soft">
                <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 primary border border-primary rounded-lg
                  py-2.5 px-4 font-semibold bg-primary text-white" aria-haspopup="dialog" :disabled="saving" :aria-label="`Edit ${user.username}`" title="Edit akun" @click="openEditor($event, user)"><Pencil :size="18" aria-hidden="true" /></button>
                <button class="cursor-pointer disabled:cursor-not-allowed disabled:opacity-65 danger border rounded-lg py-2.5
                  px-4 font-semibold bg-action-red text-surface border-action-red focus-visible:outline-action-red
                 " aria-haspopup="dialog" :disabled="saving" :aria-label="`Hapus ${user.username}`" title="Hapus akun" @click="confirmDelete($event, user)"><Trash2 :size="18" aria-hidden="true" /></button>
              </div></td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="error" class="grid w-full justify-items-start gap-3" role="alert">
        <p class="m-0 error text-action-red">{{ error }}</p>
        <button type="button" class="cursor-pointer secondary border rounded-lg py-2.5 px-4 font-semibold bg-surface
          text-ink border-control-border [&:hover:not(:disabled)]:bg-surface-hover" @click="retry">Coba lagi</button>
      </div>
      <p v-else-if="loading && !rows.length" class="m-0 text-[.8125rem] text-ink-muted" role="status">Memuat…</p>
      <SearchEmptyState v-else-if="!visibleRows.length && query.trim()" :query="query.trim()"
        title="Akun tidak ditemukan" hint="Periksa ejaan atau hapus kata kunci untuk melihat semua akun." />
      <p v-else-if="!rows.length" class="m-0 text-muted [.manager-shell_&]:text-ink-muted">Belum ada akun.</p>
    </section>

    <dialog ref="dialog" class="panel m-auto w-[min(30rem,calc(100%_-_2rem))] max-w-none max-h-[calc(100dvh_-_2rem)] overflow-auto
      rounded-[16px] border border-border-subtle bg-surface p-0 font-[inherit] text-ink wrap-anywhere
      shadow-[0_16px_40px_-12px_rgba(23,25,35,0.22)]" aria-labelledby="delete-title" aria-describedby="delete-impact"
      @close="restoreFocus" @cancel="saving && $event.preventDefault()">
      <div class="grid gap-4 p-5 sm:p-6">
        <div class="flex items-start gap-4">
          <span class="grid size-11 flex-none place-items-center rounded-[12px] bg-action-red-soft text-action-red" aria-hidden="true">
            <Trash2 :size="20" :stroke-width="2" />
          </span>
          <div class="min-w-0 flex-1">
            <h2 class="m-0 text-balance text-lg font-semibold leading-snug tracking-[-.01em]" id="delete-title">Hapus akun “{{ selected?.username }}”?</h2>
            <p class="m-0 mt-2 text-balance text-sm leading-[1.55] text-ink-muted" id="delete-impact">
              Akun <strong>{{ selected?.display_name }}</strong> tidak bisa login kembali dan semua sesinya akan diakhiri. Riwayat transaksi tetap tersimpan.
            </p>
          </div>
        </div>
        <p v-if="deleteError" role="alert" class="m-0 flex items-start gap-2.5 rounded-[12px] border border-action-red/25 bg-action-red-soft px-3.5 py-3 text-sm leading-6 text-ink">
          <CircleAlert class="mt-1 size-4 flex-none text-action-red" :stroke-width="2" aria-hidden="true" />
          <span>{{ deleteError }}</span>
        </p>
      </div>
      <div class="flex flex-col gap-2 border-t border-border-subtle bg-surface px-5 py-4 sm:flex-row sm:justify-end sm:px-6">
        <button type="button" class="inline-flex min-h-11 min-w-[5.5rem] cursor-pointer items-center justify-center rounded-lg border border-action-red bg-action-red
          px-4 text-sm font-semibold text-white transition-[filter,box-shadow] duration-150
          hover:not-disabled:brightness-90 active:not-disabled:translate-y-px disabled:cursor-not-allowed disabled:opacity-60
          focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-action-red motion-reduce:transition-none" :disabled="saving" autofocus @click="dialog.close()">Batal</button>
        <button type="button" class="inline-flex min-h-11 min-w-[5.5rem] cursor-pointer items-center justify-center gap-2 rounded-lg border border-primary bg-primary
          px-4 text-sm font-semibold text-white transition-[filter,box-shadow] duration-150
          active:not-disabled:translate-y-px disabled:cursor-not-allowed disabled:opacity-60
          focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary motion-reduce:transition-none" :disabled="saving" :aria-busy="saving" @click="removeAccount">
          <span v-if="saving" class="spinner inline-block size-[1em] flex-none animate-spin rounded-full border-2 border-current border-e-transparent [animation-duration:.7s] motion-reduce:animate-none" aria-hidden="true"></span>
          {{ saving ? 'Menghapus…' : 'Hapus akun' }}
        </button>
      </div>
    </dialog>
  </main>
</template>

