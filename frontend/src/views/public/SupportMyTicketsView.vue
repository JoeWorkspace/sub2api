<template>
  <div class="min-h-screen bg-gradient-to-br from-slate-50 via-white to-cyan-50 dark:from-dark-950 dark:via-dark-900 dark:to-dark-950">
    <header class="border-b border-white/60 bg-white/80 backdrop-blur dark:border-dark-800 dark:bg-dark-900/80">
      <div class="mx-auto flex max-w-7xl items-center justify-between px-6 py-4">
        <router-link to="/home" class="flex items-center gap-3">
          <div class="h-10 w-10 overflow-hidden rounded-2xl shadow-md">
            <img :src="appStore.siteLogo || '/logo.png'" alt="Logo" class="h-full w-full object-contain" />
          </div>
          <div>
            <div class="text-sm font-semibold text-gray-900 dark:text-white">{{ appStore.siteName }}</div>
            <div class="text-xs text-gray-500 dark:text-dark-400">{{ t('support.subtitle') }}</div>
          </div>
        </router-link>

        <div class="flex items-center gap-3">
          <router-link to="/support" class="btn btn-secondary">{{ t('support.communityTicketsTab') }}</router-link>
          <router-link :to="authStore.isAdmin ? '/admin/dashboard' : '/dashboard'" class="btn btn-primary">
            {{ t('home.dashboard') }}
          </router-link>
        </div>
      </div>
    </header>

    <main class="mx-auto max-w-7xl px-6 py-10">
      <section class="mb-8 grid gap-6 lg:grid-cols-[minmax(0,1.5fr)_420px]">
        <div class="rounded-[28px] border border-cyan-100 bg-white p-8 shadow-[0_24px_80px_-36px_rgba(8,145,178,0.45)] dark:border-cyan-900/40 dark:bg-dark-900">
          <div class="mb-4 inline-flex items-center gap-2 rounded-full bg-cyan-50 px-3 py-1 text-xs font-semibold uppercase tracking-[0.18em] text-cyan-700 dark:bg-cyan-500/10 dark:text-cyan-300">
            {{ t('support.myBoard') }}
          </div>
          <h1 class="max-w-2xl text-3xl font-bold text-gray-900 dark:text-white md:text-4xl">
            {{ t('support.myTitle') }}
          </h1>
          <p class="mt-4 max-w-3xl text-sm leading-7 text-gray-600 dark:text-dark-300">
            {{ t('support.myDescription') }}
          </p>

          <div class="mt-6 flex flex-wrap gap-3">
            <router-link to="/support/me" class="inline-flex items-center rounded-full bg-cyan-600 px-4 py-2 text-sm font-medium text-white shadow-md shadow-cyan-600/20">
              {{ t('support.myTicketsTab') }}
            </router-link>
            <router-link to="/support" class="inline-flex items-center rounded-full border border-slate-200 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:border-cyan-200 hover:text-cyan-700 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200 dark:hover:border-cyan-800 dark:hover:text-cyan-300">
              {{ t('support.communityTicketsTab') }}
            </router-link>
          </div>

          <div class="mt-8 grid gap-3 md:grid-cols-3">
            <div class="rounded-2xl border border-slate-200 bg-slate-50 p-4 dark:border-dark-700 dark:bg-dark-800/80">
              <div class="text-xs uppercase tracking-wide text-slate-500 dark:text-dark-400">{{ t('support.stats.total') }}</div>
              <div class="mt-2 text-2xl font-semibold text-slate-900 dark:text-white">{{ pagination.total }}</div>
            </div>
            <div class="rounded-2xl border border-cyan-200 bg-cyan-50 p-4 dark:border-cyan-900/40 dark:bg-cyan-500/10">
              <div class="text-xs uppercase tracking-wide text-cyan-700 dark:text-cyan-300">{{ t('support.stats.open') }}</div>
              <div class="mt-2 text-2xl font-semibold text-cyan-900 dark:text-cyan-100">{{ openCount }}</div>
            </div>
            <div class="rounded-2xl border border-emerald-200 bg-emerald-50 p-4 dark:border-emerald-900/40 dark:bg-emerald-500/10">
              <div class="text-xs uppercase tracking-wide text-emerald-700 dark:text-emerald-300">{{ t('support.stats.resolved') }}</div>
              <div class="mt-2 text-2xl font-semibold text-emerald-900 dark:text-emerald-100">{{ resolvedCount }}</div>
            </div>
          </div>
        </div>

        <div class="rounded-[28px] border border-amber-200 bg-gradient-to-br from-amber-50 via-white to-orange-50 p-8 shadow-[0_24px_80px_-42px_rgba(249,115,22,0.45)] dark:border-amber-900/30 dark:from-amber-500/10 dark:via-dark-900 dark:to-dark-900">
          <div class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('support.formTitle') }}</div>
          <p class="mt-2 text-sm leading-6 text-gray-600 dark:text-dark-300">
            {{ t('support.formHint') }}
          </p>

          <form class="mt-6 space-y-4" @submit.prevent="submitTicket">
            <div>
              <label class="input-label">{{ t('support.fields.title') }}</label>
              <input v-model="form.title" type="text" class="input" :placeholder="t('support.placeholders.title')" required />
            </div>
            <div>
              <label class="input-label">{{ t('support.fields.category') }}</label>
              <select v-model="form.category" class="input">
                <option v-for="option in categoryOptions" :key="option.value" :value="option.value">{{ option.label }}</option>
              </select>
            </div>
            <div>
              <label class="input-label">{{ t('support.fields.content') }}</label>
              <textarea v-model="form.content" class="input min-h-36" :placeholder="t('support.placeholders.content')" required />
            </div>
            <div class="grid gap-4 md:grid-cols-2">
              <div>
                <label class="input-label">{{ t('support.fields.reporterName') }}</label>
                <input v-model="form.reporter_name" type="text" class="input" required />
              </div>
              <div>
                <label class="input-label">{{ t('support.fields.reporterEmail') }}</label>
                <input v-model="form.reporter_email" type="email" class="input" readonly />
              </div>
            </div>

            <div class="rounded-2xl border border-amber-200 bg-white/80 px-4 py-3 text-xs leading-6 text-amber-800 dark:border-amber-900/40 dark:bg-dark-800/80 dark:text-amber-200">
              {{ t('support.currentAccountNotice') }}
            </div>

            <button type="submit" class="btn btn-primary w-full" :disabled="creating">
              {{ creating ? t('common.loading') : t('support.submitTicket') }}
            </button>
          </form>
        </div>
      </section>

      <section class="rounded-[28px] border border-white/70 bg-white/85 p-6 shadow-[0_24px_80px_-44px_rgba(15,23,42,0.35)] backdrop-blur dark:border-dark-800 dark:bg-dark-900/80">
        <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
          <div class="flex flex-1 flex-col gap-3 md:flex-row">
            <input v-model="filters.search" type="text" class="input flex-1" :placeholder="t('support.filters.searchPlaceholder')" @keyup.enter="applyFilters" />
            <select v-model="filters.category" class="input md:w-44">
              <option value="">{{ t('support.filters.allCategories') }}</option>
              <option v-for="option in categoryOptions" :key="option.value" :value="option.value">{{ option.label }}</option>
            </select>
            <select v-model="filters.status" class="input md:w-44">
              <option value="">{{ t('support.filters.allStatuses') }}</option>
              <option v-for="option in statusOptions" :key="option.value" :value="option.value">{{ option.label }}</option>
            </select>
          </div>

          <div class="flex items-center gap-3">
            <button class="btn btn-secondary" @click="resetFilters">{{ t('common.reset') }}</button>
            <button class="btn btn-primary" @click="applyFilters">{{ t('common.search') }}</button>
          </div>
        </div>

        <div v-if="loading" class="py-16 text-center text-sm text-gray-500 dark:text-dark-400">
          {{ t('common.loading') }}
        </div>

        <div v-else-if="tickets.length === 0" class="py-16 text-center">
          <div class="text-lg font-semibold text-gray-900 dark:text-white">{{ t('support.myEmptyTitle') }}</div>
          <div class="mt-2 text-sm text-gray-500 dark:text-dark-400">{{ t('support.myEmptyDescription') }}</div>
        </div>

        <div v-else class="mt-6 grid gap-4">
          <router-link
            v-for="ticket in tickets"
            :key="ticket.id"
            :to="`/support/${ticket.id}`"
            class="group rounded-3xl border border-slate-200 bg-slate-50/80 p-5 transition-all hover:-translate-y-0.5 hover:border-cyan-200 hover:bg-white hover:shadow-lg dark:border-dark-700 dark:bg-dark-800/70 dark:hover:border-cyan-800"
          >
            <div class="flex flex-col gap-3 lg:flex-row lg:items-start lg:justify-between">
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span :class="['badge', categoryBadgeClass(ticket.category)]">{{ categoryLabel(ticket.category) }}</span>
                  <span :class="['badge', statusBadgeClass(ticket.status)]">{{ statusLabel(ticket.status) }}</span>
                  <span class="text-xs text-gray-400">#{{ ticket.id }}</span>
                </div>
                <h2 class="mt-3 text-lg font-semibold text-gray-900 transition-colors group-hover:text-cyan-700 dark:text-white dark:group-hover:text-cyan-300">
                  {{ ticket.title }}
                </h2>
                <div class="mt-2 text-xs text-gray-500 dark:text-dark-400">
                  {{ ticket.reporter_name }} · {{ ticket.reporter_email }}
                </div>
                <p class="mt-2 line-clamp-2 text-sm leading-6 text-gray-600 dark:text-dark-300">
                  {{ excerpt(ticket.content) }}
                </p>
                <div v-if="ticket.public_reply" class="mt-4 rounded-2xl border border-emerald-200 bg-emerald-50/80 px-4 py-3 text-sm text-emerald-900 dark:border-emerald-900/30 dark:bg-emerald-500/10 dark:text-emerald-100">
                  <div class="mb-1 text-xs font-semibold uppercase tracking-wide text-emerald-700 dark:text-emerald-300">{{ t('support.officialReply') }}</div>
                  <div class="line-clamp-2">{{ excerpt(ticket.public_reply) }}</div>
                </div>
              </div>

              <div class="shrink-0 text-xs text-gray-500 dark:text-dark-400 lg:pl-6">
                <div>{{ t('support.createdAt') }}: {{ formatDateTime(ticket.created_at) }}</div>
                <div class="mt-1">{{ t('support.updatedAt') }}: {{ formatDateTime(ticket.updated_at) }}</div>
              </div>
            </div>
          </router-link>
        </div>

        <div class="mt-6">
          <Pagination
            v-if="pagination.total > 0"
            :page="pagination.page"
            :total="pagination.total"
            :page-size="pagination.page_size"
            @update:page="handlePageChange"
            @update:pageSize="handlePageSizeChange"
          />
        </div>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ticketsAPI } from '@/api'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { formatDateTime } from '@/utils/format'
import type { CreateSupportTicketRequest, PublicSupportTicket, SupportTicketCategory, SupportTicketStatus } from '@/types'
import Pagination from '@/components/common/Pagination.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const authStore = useAuthStore()

const tickets = ref<PublicSupportTicket[]>([])
const loading = ref(false)
const creating = ref(false)

const filters = reactive({
  search: '',
  category: '',
  status: ''
})

const pagination = reactive({
  page: 1,
  page_size: 12,
  total: 0,
  pages: 0
})

const form = reactive<CreateSupportTicketRequest>({
  title: '',
  category: 'other',
  content: '',
  reporter_name: '',
  reporter_email: ''
})

const categoryOptions = computed(() => [
  { value: 'account' as SupportTicketCategory, label: t('support.categories.account') },
  { value: 'node' as SupportTicketCategory, label: t('support.categories.node') },
  { value: 'billing' as SupportTicketCategory, label: t('support.categories.billing') },
  { value: 'feature' as SupportTicketCategory, label: t('support.categories.feature') },
  { value: 'bounty' as SupportTicketCategory, label: t('support.categories.bounty') },
  { value: 'other' as SupportTicketCategory, label: t('support.categories.other') }
])

const statusOptions = computed(() => [
  { value: 'open' as SupportTicketStatus, label: t('support.statuses.open') },
  { value: 'in_progress' as SupportTicketStatus, label: t('support.statuses.inProgress') },
  { value: 'review_pending' as SupportTicketStatus, label: t('support.statuses.reviewPending') },
  { value: 'rewarded' as SupportTicketStatus, label: t('support.statuses.rewarded') },
  { value: 'resolved' as SupportTicketStatus, label: t('support.statuses.resolved') },
  { value: 'closed' as SupportTicketStatus, label: t('support.statuses.closed') }
])

const openCount = computed(() => tickets.value.filter((ticket) => ticket.status === 'open' || ticket.status === 'in_progress' || ticket.status === 'review_pending').length)
const resolvedCount = computed(() => tickets.value.filter((ticket) => ticket.status === 'rewarded' || ticket.status === 'resolved' || ticket.status === 'closed').length)

watch(
  () => authStore.user,
  (user) => {
    if (!user) return
    form.reporter_name = user.username || user.email.split('@')[0]
    form.reporter_email = user.email
  },
  { immediate: true }
)

async function ensureAuthenticated() {
  if (authStore.isAuthenticated) return true
  await router.replace({ path: '/login', query: { redirect: route.fullPath } })
  return false
}

async function loadTickets() {
  if (!(await ensureAuthenticated())) return

  try {
    loading.value = true
    const result = await ticketsAPI.listMine(pagination.page, pagination.page_size, {
      search: filters.search || undefined,
      category: (filters.category || undefined) as SupportTicketCategory | undefined,
      status: (filters.status || undefined) as SupportTicketStatus | undefined
    })
    tickets.value = result.items
    pagination.total = result.total
    pagination.page = result.page
    pagination.page_size = result.page_size
    pagination.pages = result.pages
  } catch (error: any) {
    console.error('Failed to load my support tickets', error)
    appStore.showError(error?.message || t('support.loadFailed'))
  } finally {
    loading.value = false
  }
}

function applyFilters() {
  pagination.page = 1
  void loadTickets()
}

function resetFilters() {
  filters.search = ''
  filters.category = ''
  filters.status = ''
  pagination.page = 1
  void loadTickets()
}

function handlePageChange(page: number) {
  pagination.page = page
  void loadTickets()
}

function handlePageSizeChange(pageSize: number) {
  pagination.page_size = pageSize
  pagination.page = 1
  void loadTickets()
}

async function submitTicket() {
  try {
    creating.value = true
    const created = await ticketsAPI.createAuthenticated({ ...form })
    appStore.showSuccess(t('support.submitSuccess'))
    await router.push(`/support/${created.id}`)
  } catch (error: any) {
    console.error('Failed to create support ticket', error)
    appStore.showError(error?.message || t('support.submitFailed'))
  } finally {
    creating.value = false
  }
}

function excerpt(value: string) {
  return value.replace(/\s+/g, ' ').trim()
}

function categoryLabel(category: string) {
  return t(`support.categories.${category}`)
}

function statusLabel(status: string) {
  return status === 'in_progress' ? t('support.statuses.inProgress') : t(`support.statuses.${status}`)
}

function categoryBadgeClass(category: string) {
  switch (category) {
    case 'account':
      return 'badge-blue'
    case 'node':
      return 'badge-purple'
    case 'billing':
      return 'badge-warning'
    case 'feature':
      return 'badge-success'
    case 'bounty':
      return 'badge-primary'
    default:
      return 'badge-gray'
  }
}

function statusBadgeClass(status: string) {
  switch (status) {
    case 'open':
      return 'badge-warning'
    case 'in_progress':
      return 'badge-blue'
    case 'review_pending':
      return 'badge-warning'
    case 'rewarded':
      return 'badge-success'
    case 'resolved':
      return 'badge-success'
    case 'closed':
      return 'badge-gray'
    default:
      return 'badge-gray'
  }
}

watch(
  () => route.fullPath,
  () => {
    pagination.page = 1
    void loadTickets()
  },
  { immediate: true }
)
</script>
