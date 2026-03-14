<template>
  <div class="min-h-screen bg-gradient-to-br from-slate-50 via-white to-cyan-50 dark:from-dark-950 dark:via-dark-900 dark:to-dark-950">
    <header class="border-b border-white/60 bg-white/80 backdrop-blur dark:border-dark-800 dark:bg-dark-900/80">
      <div class="mx-auto flex max-w-5xl items-center justify-between px-6 py-4">
        <router-link :to="backToListPath" class="inline-flex items-center gap-2 text-sm font-medium text-gray-700 hover:text-cyan-700 dark:text-dark-200 dark:hover:text-cyan-300">
          <span>&larr;</span>
          {{ t('support.backToList') }}
        </router-link>
        <router-link :to="authStore.isAdmin ? '/admin/dashboard' : '/dashboard'" class="btn btn-primary">
          {{ t('home.dashboard') }}
        </router-link>
      </div>
    </header>

    <main class="mx-auto max-w-5xl px-6 py-10">
      <div v-if="loading" class="rounded-[28px] border border-white/70 bg-white/85 p-10 text-center text-sm text-gray-500 shadow-xl backdrop-blur dark:border-dark-800 dark:bg-dark-900/80 dark:text-dark-400">{{ t('common.loading') }}</div>
      <div v-else-if="errorMessage" class="rounded-[28px] border border-red-200 bg-red-50 p-10 text-center shadow-xl dark:border-red-900/40 dark:bg-red-500/10"><div class="text-lg font-semibold text-red-700 dark:text-red-300">{{ errorMessage }}</div></div>

      <section v-else-if="ticket" class="space-y-6">
        <div class="rounded-[28px] border border-white/70 bg-white/90 p-8 shadow-[0_24px_80px_-44px_rgba(15,23,42,0.35)] backdrop-blur dark:border-dark-800 dark:bg-dark-900/85">
          <div class="flex flex-wrap items-center gap-2">
            <span :class="['badge', categoryBadgeClass(ticket.category)]">{{ categoryLabel(ticket.category) }}</span>
            <span :class="['badge', statusBadgeClass(ticket.status)]">{{ statusLabel(ticket.status) }}</span>
            <span class="text-xs text-gray-400">#{{ ticket.id }}</span>
          </div>
          <h1 class="mt-4 text-3xl font-bold text-gray-900 dark:text-white">{{ ticket.title }}</h1>
          <div class="mt-4 grid gap-3 text-sm text-gray-500 dark:text-dark-400 md:grid-cols-2">
            <span>{{ t('support.createdAt') }}: {{ formatDateTime(ticket.created_at) }}</span>
            <span>{{ t('support.updatedAt') }}: {{ formatDateTime(ticket.updated_at) }}</span>
            <span>{{ t('support.reporterLabel') }}: {{ ticket.reporter_name }}</span>
            <span>{{ t('support.reporterEmailLabel') }}: {{ ticket.reporter_email }}</span>
          </div>
          <div v-if="canMarkUnresolved" class="mt-6 flex justify-end">
            <button class="btn btn-secondary" :disabled="markingUnresolved" @click="markUnresolved">{{ markingUnresolved ? t('common.loading') : t('support.markUnresolved') }}</button>
          </div>
        </div>

        <article class="rounded-[28px] border border-white/70 bg-white/90 p-8 shadow-[0_24px_80px_-44px_rgba(15,23,42,0.35)] backdrop-blur dark:border-dark-800 dark:bg-dark-900/85">
          <div class="mb-4 text-sm font-semibold uppercase tracking-[0.18em] text-gray-500 dark:text-dark-400">{{ t('support.ticketContent') }}</div>
          <div class="markdown-body prose prose-sm max-w-none dark:prose-invert" v-html="renderMarkdown(ticket.content)"></div>
        </article>

        <section v-if="ticket.public_reply" class="rounded-[28px] border border-emerald-200 bg-emerald-50/90 p-8 shadow-[0_24px_80px_-44px_rgba(16,185,129,0.35)] dark:border-emerald-900/30 dark:bg-emerald-500/10">
          <div class="mb-4 text-sm font-semibold uppercase tracking-[0.18em] text-emerald-700 dark:text-emerald-300">{{ t('support.officialReply') }}</div>
          <div class="markdown-body prose prose-sm max-w-none text-emerald-950 dark:prose-invert dark:text-emerald-50" v-html="renderMarkdown(ticket.public_reply)"></div>
        </section>

        <section class="rounded-[28px] border border-white/70 bg-white/90 p-8 shadow-[0_24px_80px_-44px_rgba(15,23,42,0.35)] backdrop-blur dark:border-dark-800 dark:bg-dark-900/85">
          <div class="mb-6 text-sm font-semibold uppercase tracking-[0.18em] text-gray-500 dark:text-dark-400">{{ t('support.timelineTitle') }}</div>
          <div v-if="timelineLoading" class="text-sm text-gray-500 dark:text-dark-400">{{ t('common.loading') }}</div>
          <div v-else-if="updates.length === 0" class="text-sm text-gray-500 dark:text-dark-400">{{ t('support.timelineEmpty') }}</div>
          <div v-else class="space-y-5">
            <div v-for="update in updates" :key="update.id" class="flex gap-4">
              <div class="mt-1 h-3 w-3 rounded-full" :class="timelineDotClass(update.kind)"></div>
              <div class="flex-1 border-b border-gray-100 pb-5 last:border-0 last:pb-0 dark:border-dark-800">
                <div class="flex flex-wrap items-center gap-3">
                  <div class="text-sm font-semibold text-gray-900 dark:text-white">{{ timelineTitle(update) }}</div>
                  <div class="text-xs text-gray-500 dark:text-dark-400">{{ formatDateTime(update.created_at) }}</div>
                </div>
                <div v-if="update.content" class="mt-2 whitespace-pre-wrap text-sm leading-6 text-gray-600 dark:text-dark-300">{{ update.content }}</div>
              </div>
            </div>
          </div>
        </section>

        <section class="rounded-[28px] border border-white/70 bg-white/90 p-8 shadow-[0_24px_80px_-44px_rgba(15,23,42,0.35)] backdrop-blur dark:border-dark-800 dark:bg-dark-900/85">
          <div class="mb-6 flex items-center justify-between gap-4">
            <div>
              <div class="text-sm font-semibold uppercase tracking-[0.18em] text-gray-500 dark:text-dark-400">{{ t('support.commentsTitle') }}</div>
              <div class="mt-1 text-sm text-gray-500 dark:text-dark-400">{{ t('support.commentsHint') }}</div>
            </div>
          </div>

          <div class="rounded-2xl border border-gray-200 bg-gray-50/80 p-4 dark:border-dark-700 dark:bg-dark-800/70">
            <textarea v-model="commentForm.content" class="input min-h-28" :placeholder="t('support.commentPlaceholder')"></textarea>
            <div class="mt-3 flex justify-end">
              <button class="btn btn-primary" :disabled="commentSubmitting || !commentForm.content.trim()" @click="submitComment">{{ commentSubmitting ? t('common.loading') : t('support.submitComment') }}</button>
            </div>
          </div>

          <div class="mt-6">
            <div v-if="commentsLoading" class="text-sm text-gray-500 dark:text-dark-400">{{ t('common.loading') }}</div>
            <div v-else-if="comments.length === 0" class="text-sm text-gray-500 dark:text-dark-400">{{ t('support.commentsEmpty') }}</div>
            <div v-else class="space-y-4">
              <div v-for="comment in comments" :key="comment.id" class="rounded-2xl border border-gray-200 bg-white p-5 dark:border-dark-700 dark:bg-dark-800/70">
                <div class="flex flex-wrap items-center gap-3">
                  <div class="text-sm font-semibold text-gray-900 dark:text-white">{{ comment.author_name }}</div>
                  <div class="text-xs text-gray-500 dark:text-dark-400">{{ comment.author_email }}</div>
                  <span v-if="comment.solution_status === 'pending_review'" class="badge badge-warning">{{ t('support.solutionStatuses.pendingReview') }}</span>
                  <span v-else-if="comment.solution_status === 'approved'" class="badge badge-success">{{ t('support.solutionStatuses.approved') }}</span>
                  <span v-else-if="comment.solution_status === 'rejected'" class="badge badge-gray">{{ t('support.solutionStatuses.rejected') }}</span>
                  <div class="text-xs text-gray-500 dark:text-dark-400">{{ formatDateTime(comment.created_at) }}</div>
                </div>
                <div class="mt-3 whitespace-pre-wrap text-sm leading-6 text-gray-700 dark:text-dark-200">{{ comment.content }}</div>
                <div v-if="comment.review_note" class="mt-3 rounded-xl border border-gray-200 bg-gray-50 px-3 py-2 text-xs text-gray-600 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-300">{{ comment.review_note }}</div>
                <div v-if="canMarkResolved(comment)" class="mt-4 flex justify-end">
                  <button class="btn btn-secondary" :disabled="markingCommentId === comment.id" @click="markResolved(comment.id)">{{ markingCommentId === comment.id ? t('common.loading') : t('support.markResolved') }}</button>
                </div>
              </div>
            </div>
          </div>
        </section>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ticketsAPI } from '@/api'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { formatDateTime } from '@/utils/format'
import { renderMarkdown } from '@/utils/markdown'
import type { PublicSupportTicket, SupportTicketComment, SupportTicketUpdate } from '@/types'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const authStore = useAuthStore()

const loading = ref(false)
const timelineLoading = ref(false)
const commentsLoading = ref(false)
const commentSubmitting = ref(false)
const markingCommentId = ref<number | null>(null)
const markingUnresolved = ref(false)
const errorMessage = ref('')
const ticket = ref<PublicSupportTicket | null>(null)
const updates = ref<SupportTicketUpdate[]>([])
const comments = ref<SupportTicketComment[]>([])
const commentForm = reactive({ content: '' })

const currentUserId = computed(() => authStore.user?.id)
const isReporter = computed(() => !!ticket.value?.reporter_user_id && ticket.value.reporter_user_id === currentUserId.value)
const canMarkUnresolved = computed(() => isReporter.value && ticket.value?.status === 'review_pending')
const backToListPath = computed(() => isReporter.value ? '/support/me' : '/support')

function categoryLabel(category: string) { return t(`support.categories.${category}`) }
function statusLabel(status: string) { return status === 'in_progress' ? t('support.statuses.inProgress') : t(`support.statuses.${status}`) }
function categoryBadgeClass(category: string) { switch (category) { case 'account': return 'badge-blue'; case 'node': return 'badge-purple'; case 'billing': return 'badge-warning'; case 'feature': return 'badge-success'; case 'bounty': return 'badge-primary'; default: return 'badge-gray' } }
function statusBadgeClass(status: string) { switch (status) { case 'open': return 'badge-warning'; case 'in_progress': return 'badge-blue'; case 'review_pending': return 'badge-warning'; case 'rewarded': return 'badge-success'; case 'resolved': return 'badge-success'; case 'closed': return 'badge-gray'; default: return 'badge-gray' } }
function timelineTitle(update: SupportTicketUpdate) { if (update.kind === 'created') return t('support.timeline.created'); if (update.kind === 'status') { const from = update.status_from ? statusLabel(update.status_from) : ''; const to = update.status_to ? statusLabel(update.status_to) : ''; return t('support.timeline.statusChanged', { from, to }) }; if (update.kind === 'reward') return t('support.timeline.rewardIssued'); return t('support.timeline.note') }
function timelineDotClass(kind: string) { switch (kind) { case 'status': return 'bg-cyan-500'; case 'reward': return 'bg-amber-500'; case 'created': return 'bg-slate-400'; default: return 'bg-emerald-500' } }
function canMarkResolved(comment: SupportTicketComment) { const status = ticket.value?.status; return isReporter.value && (status === 'open' || status === 'in_progress') && comment.author_user_id !== currentUserId.value && comment.solution_status === 'none' }

async function ensureAuthenticated() {
  if (authStore.isAuthenticated) return true
  await router.replace({ path: '/login', query: { redirect: route.fullPath } })
  return false
}

async function loadTicket() {
  const id = Number(route.params.id)
  if (!Number.isFinite(id) || id <= 0) { errorMessage.value = t('support.invalidTicket'); return }
  try { loading.value = true; ticket.value = await ticketsAPI.getById(id) } catch (error: any) { console.error('Failed to load support ticket', error); errorMessage.value = error?.message || t('support.loadFailed') } finally { loading.value = false }
}
async function loadUpdates() { const id = Number(route.params.id); if (!Number.isFinite(id) || id <= 0) return; try { timelineLoading.value = true; updates.value = await ticketsAPI.listUpdates(id) } catch (error) { console.error('Failed to load support ticket updates', error) } finally { timelineLoading.value = false } }
async function loadComments() { const id = Number(route.params.id); if (!Number.isFinite(id) || id <= 0) return; try { commentsLoading.value = true; comments.value = await ticketsAPI.listComments(id) } catch (error) { console.error('Failed to load support ticket comments', error) } finally { commentsLoading.value = false } }
async function submitComment() {
  const id = Number(route.params.id)
  if (!Number.isFinite(id) || id <= 0 || !commentForm.content.trim()) return
  try {
    commentSubmitting.value = true
    await ticketsAPI.addComment(id, { content: commentForm.content.trim() })
    commentForm.content = ''
    appStore.showSuccess(t('support.commentAdded'))
    await loadComments()
  } catch (error: any) {
    console.error('Failed to add support ticket comment', error)
    appStore.showError(error?.message || t('support.commentAddFailed'))
  } finally { commentSubmitting.value = false }
}
async function markResolved(commentId: number) {
  const id = Number(route.params.id)
  if (!Number.isFinite(id) || id <= 0) return
  try {
    markingCommentId.value = commentId
    const result = await ticketsAPI.markResolved(id, commentId)
    ticket.value = result.ticket
    appStore.showSuccess(t('support.markResolvedSuccess'))
    await Promise.all([loadComments(), loadUpdates()])
  } catch (error: any) {
    console.error('Failed to mark solution resolved', error)
    appStore.showError(error?.message || t('support.markResolvedFailed'))
  } finally { markingCommentId.value = null }
}
async function markUnresolved() {
  const id = Number(route.params.id)
  if (!Number.isFinite(id) || id <= 0) return
  try {
    markingUnresolved.value = true
    ticket.value = await ticketsAPI.markUnresolved(id)
    appStore.showSuccess(t('support.markUnresolvedSuccess'))
    await Promise.all([loadComments(), loadUpdates()])
  } catch (error: any) {
    console.error('Failed to mark ticket unresolved', error)
    appStore.showError(error?.message || t('support.markUnresolvedFailed'))
  } finally { markingUnresolved.value = false }
}

onMounted(async () => { if (!(await ensureAuthenticated())) return; await Promise.all([loadTicket(), loadUpdates(), loadComments()]) })
</script>
