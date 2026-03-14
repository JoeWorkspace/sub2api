<template>
  <AppLayout>
    <TablePageLayout>
      <template #filters>
        <div class="flex flex-wrap items-center gap-3">
          <input v-model="filters.search" type="text" class="input flex-1 sm:max-w-64" :placeholder="t('admin.tickets.searchPlaceholder')" @keyup.enter="applyFilters" />
          <select v-model="filters.category" class="input w-40"><option value="">{{ t('admin.tickets.allCategories') }}</option><option v-for="option in categoryOptions" :key="option.value" :value="option.value">{{ option.label }}</option></select>
          <select v-model="filters.status" class="input w-40"><option value="">{{ t('admin.tickets.allStatuses') }}</option><option v-for="option in statusOptions" :key="option.value" :value="option.value">{{ option.label }}</option></select>
          <select v-model="filters.visibility" class="input w-40"><option value="">{{ t('admin.tickets.allVisibility') }}</option><option v-for="option in visibilityOptions" :key="option.value" :value="option.value">{{ option.label }}</option></select>
          <div class="flex items-center gap-2"><button class="btn btn-secondary" @click="resetFilters">{{ t('common.reset') }}</button><button class="btn btn-primary" @click="applyFilters">{{ t('common.search') }}</button></div>
        </div>
      </template>

      <template #table>
        <DataTable :columns="columns" :data="tickets" :loading="loading">
          <template #cell-title="{ row }"><div class="min-w-0"><div class="truncate font-medium text-gray-900 dark:text-white">{{ row.title }}</div><div class="mt-1 flex items-center gap-2 text-xs text-gray-500 dark:text-dark-400"><span>#{{ row.id }}</span><span>{{ row.reporter_name }}</span><span>{{ row.reporter_email }}</span></div></div></template>
          <template #cell-category="{ value }"><span :class="['badge', categoryBadgeClass(value)]">{{ categoryLabel(value) }}</span></template>
          <template #cell-status="{ value }"><span :class="['badge', statusBadgeClass(value)]">{{ statusLabel(value) }}</span></template>
          <template #cell-visibility="{ value }"><span :class="['badge', value === 'public' ? 'badge-blue' : 'badge-gray']">{{ visibilityLabel(value) }}</span></template>
          <template #cell-updatedAt="{ value }"><span class="text-sm text-gray-500 dark:text-dark-400">{{ formatDateTime(value) }}</span></template>
          <template #cell-actions="{ row }"><button class="rounded-lg p-2 text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-dark-700 dark:hover:text-gray-200" :title="t('common.edit')" @click="openEdit(row)"><Icon name="edit" size="sm" /></button></template>
          <template #empty><EmptyState :title="t('admin.tickets.emptyTitle')" :description="t('admin.tickets.emptyDescription')" /></template>
        </DataTable>
      </template>

      <template #pagination><Pagination v-if="pagination.total > 0" :page="pagination.page" :total="pagination.total" :page-size="pagination.page_size" @update:page="handlePageChange" @update:pageSize="handlePageSizeChange" /></template>
    </TablePageLayout>

    <BaseDialog :show="showEditDialog" :title="t('admin.tickets.editTicket')" width="wide" @close="closeEdit">
      <form id="ticket-form" class="space-y-4" @submit.prevent="saveTicket">
        <div><label class="input-label">{{ t('support.fields.title') }}</label><input v-model="form.title" type="text" class="input" required /></div>
        <div class="grid gap-4 md:grid-cols-3">
          <div><label class="input-label">{{ t('support.fields.category') }}</label><select v-model="form.category" class="input"><option v-for="option in categoryOptions" :key="option.value" :value="option.value">{{ option.label }}</option></select></div>
          <div><label class="input-label">{{ t('common.status') }}</label><select v-model="form.status" class="input"><option v-for="option in statusOptions" :key="option.value" :value="option.value">{{ option.label }}</option></select></div>
          <div><label class="input-label">{{ t('admin.tickets.visibility') }}</label><select v-model="form.visibility" class="input"><option v-for="option in visibilityOptions" :key="option.value" :value="option.value">{{ option.label }}</option></select></div>
        </div>
        <div class="grid gap-4 md:grid-cols-2">
          <div><label class="input-label">{{ t('support.fields.reporterName') }}</label><input v-model="form.reporter_name" type="text" class="input" required /></div>
          <div><label class="input-label">{{ t('support.fields.reporterEmail') }}</label><input v-model="form.reporter_email" type="email" class="input" required /></div>
        </div>
        <div><label class="input-label">{{ t('support.fields.content') }}</label><textarea v-model="form.content" class="input min-h-36" required /></div>
        <div><label class="input-label">{{ t('admin.tickets.publicReply') }}</label><textarea v-model="form.public_reply" class="input min-h-32" :placeholder="t('admin.tickets.publicReplyPlaceholder')" /></div>
      </form>

      <div v-if="editingId" class="mt-8 grid gap-6 border-t border-gray-100 pt-6 dark:border-dark-800 lg:grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)]">
        <div class="space-y-4">
          <div class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.tickets.commentsTitle') }}</div>
          <div v-if="commentsLoading" class="text-sm text-gray-500 dark:text-dark-400">{{ t('common.loading') }}</div>
          <div v-else-if="comments.length === 0" class="text-sm text-gray-500 dark:text-dark-400">{{ t('admin.tickets.commentsEmpty') }}</div>
          <div v-else class="space-y-3">
            <div v-for="comment in comments" :key="comment.id" class="rounded-2xl border border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-800/70">
              <div class="flex flex-wrap items-center gap-3">
                <div class="text-sm font-medium text-gray-900 dark:text-white">{{ comment.author_name }}</div>
                <span v-if="comment.solution_status === 'pending_review'" class="badge badge-warning">{{ t('support.solutionStatuses.pendingReview') }}</span>
                <span v-else-if="comment.solution_status === 'approved'" class="badge badge-success">{{ t('support.solutionStatuses.approved') }}</span>
                <span v-else-if="comment.solution_status === 'rejected'" class="badge badge-gray">{{ t('support.solutionStatuses.rejected') }}</span>
                <span class="text-xs text-gray-500 dark:text-dark-400">{{ formatDateTime(comment.created_at) }}</span>
              </div>
              <div class="mt-2 whitespace-pre-wrap text-sm text-gray-700 dark:text-dark-200">{{ comment.content }}</div>
              <div v-if="comment.review_note" class="mt-2 text-xs text-gray-500 dark:text-dark-400">{{ comment.review_note }}</div>
              <div v-if="comment.solution_status === 'pending_review'" class="mt-4 grid gap-3 rounded-xl border border-amber-200 bg-amber-50/70 p-3 dark:border-amber-900/30 dark:bg-amber-500/10">
                <textarea v-model="reviewForm.review_note" class="input min-h-20" :placeholder="t('admin.tickets.reviewNotePlaceholder')" />
                <select v-model.number="reviewForm.group_id" class="input"><option :value="0">{{ t('admin.tickets.selectRewardGroup') }}</option><option v-for="group in rewardGroups" :key="group.id" :value="group.id">{{ group.name }}</option></select>
                <input v-model.number="reviewForm.validity_days" type="number" min="1" max="36500" class="input" />
                <div class="flex items-center justify-end gap-2">
                  <button class="btn btn-secondary" :disabled="reviewingCommentId === comment.id" @click="reviewSolution(comment.id, false)">{{ t('admin.tickets.rejectSolution') }}</button>
                  <button class="btn btn-primary" :disabled="reviewingCommentId === comment.id" @click="reviewSolution(comment.id, true)">{{ reviewingCommentId === comment.id ? t('common.loading') : t('admin.tickets.approveAndReward') }}</button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <div class="space-y-4">
          <div class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.tickets.timelineTitle') }}</div>
          <div class="rounded-2xl border border-gray-200 bg-gray-50/80 p-4 dark:border-dark-700 dark:bg-dark-800/70">
            <textarea v-model="updateForm.content" class="input min-h-28" :placeholder="t('admin.tickets.addUpdatePlaceholder')" />
            <div class="mt-3 flex items-center justify-between gap-3"><select v-model="updateForm.visibility" class="input w-40"><option value="public">{{ t('admin.tickets.visibilityPublic') }}</option><option value="hidden">{{ t('admin.tickets.visibilityHidden') }}</option></select><button type="button" class="btn btn-secondary" :disabled="addingUpdate" @click="submitUpdate">{{ addingUpdate ? t('common.loading') : t('admin.tickets.addUpdate') }}</button></div>
          </div>
          <div class="space-y-3">
            <div v-if="updatesLoading" class="text-sm text-gray-500 dark:text-dark-400">{{ t('common.loading') }}</div>
            <div v-else-if="updates.length === 0" class="text-sm text-gray-500 dark:text-dark-400">{{ t('admin.tickets.timelineEmpty') }}</div>
            <div v-for="update in updates" :key="update.id" class="rounded-2xl border border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-800/70"><div class="flex flex-wrap items-center gap-3"><span :class="['badge', update.visibility === 'public' ? 'badge-blue' : 'badge-gray']">{{ visibilityLabel(update.visibility) }}</span><span class="text-sm font-medium text-gray-900 dark:text-white">{{ updateTitle(update) }}</span><span class="text-xs text-gray-500 dark:text-dark-400">{{ formatDateTime(update.created_at) }}</span></div><div v-if="update.content" class="mt-2 whitespace-pre-wrap text-sm text-gray-600 dark:text-dark-300">{{ update.content }}</div></div>
          </div>

          <div class="pt-2 text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.tickets.rewardSectionTitle') }}</div>
          <div v-if="latestRewardCode" class="rounded-2xl border border-emerald-200 bg-emerald-50/80 p-4 dark:border-emerald-900/30 dark:bg-emerald-500/10"><div class="text-xs font-semibold uppercase tracking-wide text-emerald-700 dark:text-emerald-300">{{ t('admin.tickets.latestRewardCode') }}</div><div class="mt-2 font-mono text-sm text-emerald-900 dark:text-emerald-100">{{ latestRewardCode }}</div></div>
          <div class="space-y-3">
            <div v-if="rewardHistoryLoading" class="text-sm text-gray-500 dark:text-dark-400">{{ t('common.loading') }}</div>
            <div v-else-if="rewardIssues.length === 0" class="text-sm text-gray-500 dark:text-dark-400">{{ t('admin.tickets.rewardEmpty') }}</div>
            <div v-for="issue in rewardIssues" :key="issue.id" class="rounded-2xl border border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-800/70"><div class="text-sm font-medium text-gray-900 dark:text-white">Redeem #{{ issue.redeem_code_id }}</div><div class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ formatDateTime(issue.created_at) }}</div><div class="mt-2 text-sm text-gray-600 dark:text-dark-300">{{ issue.recipient_email }} · {{ issue.validity_days }} {{ t('admin.tickets.rewardDaysUnit') }}</div><div v-if="issue.note" class="mt-2 text-sm text-gray-600 dark:text-dark-300">{{ issue.note }}</div></div>
          </div>
        </div>
      </div>

      <template #footer><div class="flex justify-end gap-3"><button type="button" class="btn btn-secondary" @click="closeEdit">{{ t('common.cancel') }}</button><button type="submit" form="ticket-form" class="btn btn-primary" :disabled="saving">{{ saving ? t('common.loading') : t('common.save') }}</button></div></template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { useAppStore } from '@/stores/app'
import { formatDateTime } from '@/utils/format'
import type { AddSupportTicketUpdateRequest, AdminGroup, AdminSupportTicket, ReviewSupportTicketSolutionRequest, SupportTicketCategory, SupportTicketComment, SupportTicketRewardIssue, SupportTicketStatus, SupportTicketUpdate, SupportTicketVisibility, UpdateSupportTicketRequest } from '@/types'
import type { Column } from '@/components/common/types'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()
const appStore = useAppStore()
const tickets = ref<AdminSupportTicket[]>([])
const rewardGroups = ref<AdminGroup[]>([])
const comments = ref<SupportTicketComment[]>([])
const updates = ref<SupportTicketUpdate[]>([])
const rewardIssues = ref<SupportTicketRewardIssue[]>([])
const latestRewardCode = ref('')
const loading = ref(false)
const saving = ref(false)
const commentsLoading = ref(false)
const updatesLoading = ref(false)
const rewardHistoryLoading = ref(false)
const addingUpdate = ref(false)
const reviewingCommentId = ref<number | null>(null)
const showEditDialog = ref(false)
const editingId = ref<number | null>(null)

const filters = reactive({ search: '', category: '', status: '', visibility: '' })
const pagination = reactive({ page: 1, page_size: 20, total: 0, pages: 0 })
const form = reactive<UpdateSupportTicketRequest>({ title: '', category: 'other', content: '', status: 'open', visibility: 'public', reporter_name: '', reporter_email: '', public_reply: '' })
const updateForm = reactive<AddSupportTicketUpdateRequest>({ content: '', visibility: 'public' })
const reviewForm = reactive<ReviewSupportTicketSolutionRequest>({ approved: true, group_id: 0, validity_days: 1, review_note: '' })

const categoryOptions = computed(() => [{ value: 'account' as SupportTicketCategory, label: t('support.categories.account') }, { value: 'node' as SupportTicketCategory, label: t('support.categories.node') }, { value: 'billing' as SupportTicketCategory, label: t('support.categories.billing') }, { value: 'feature' as SupportTicketCategory, label: t('support.categories.feature') }, { value: 'bounty' as SupportTicketCategory, label: t('support.categories.bounty') }, { value: 'other' as SupportTicketCategory, label: t('support.categories.other') }])
const statusOptions = computed(() => [{ value: 'open' as SupportTicketStatus, label: t('support.statuses.open') }, { value: 'in_progress' as SupportTicketStatus, label: t('support.statuses.inProgress') }, { value: 'review_pending' as SupportTicketStatus, label: t('support.statuses.reviewPending') }, { value: 'rewarded' as SupportTicketStatus, label: t('support.statuses.rewarded') }, { value: 'resolved' as SupportTicketStatus, label: t('support.statuses.resolved') }, { value: 'closed' as SupportTicketStatus, label: t('support.statuses.closed') }])
const visibilityOptions = computed(() => [{ value: 'public' as SupportTicketVisibility, label: t('admin.tickets.visibilityPublic') }, { value: 'hidden' as SupportTicketVisibility, label: t('admin.tickets.visibilityHidden') }])
const columns = computed<Column[]>(() => [{ key: 'title', label: t('support.fields.title') }, { key: 'category', label: t('support.fields.category') }, { key: 'status', label: t('common.status') }, { key: 'visibility', label: t('admin.tickets.visibility') }, { key: 'updatedAt', label: t('support.updatedAt') }, { key: 'actions', label: t('common.actions') }])

async function loadTickets() { try { loading.value = true; const result = await adminAPI.tickets.list(pagination.page, pagination.page_size, { search: filters.search || undefined, category: (filters.category || undefined) as SupportTicketCategory | undefined, status: (filters.status || undefined) as SupportTicketStatus | undefined, visibility: (filters.visibility || undefined) as SupportTicketVisibility | undefined }); tickets.value = result.items; pagination.total = result.total; pagination.page = result.page; pagination.page_size = result.page_size; pagination.pages = result.pages } catch (error: any) { console.error('Failed to load admin tickets', error); appStore.showError(error?.message || t('admin.tickets.loadFailed')) } finally { loading.value = false } }
async function loadRewardGroups() { try { const groups = await adminAPI.groups.getAll(); rewardGroups.value = groups.filter(group => group.subscription_type === 'subscription' && group.status === 'active') } catch (error) { console.error('Failed to load reward groups', error) } }
function applyFilters() { pagination.page = 1; loadTickets() }
function resetFilters() { filters.search=''; filters.category=''; filters.status=''; filters.visibility=''; pagination.page=1; loadTickets() }
function handlePageChange(page: number) { pagination.page = page; loadTickets() }
function handlePageSizeChange(pageSize: number) { pagination.page_size = pageSize; pagination.page = 1; loadTickets() }

async function openEdit(ticket: AdminSupportTicket) {
  editingId.value = ticket.id
  latestRewardCode.value = ''
  form.title = ticket.title; form.category = ticket.category; form.content = ticket.content; form.status = ticket.status; form.visibility = ticket.visibility; form.reporter_name = ticket.reporter_name; form.reporter_email = ticket.reporter_email; form.public_reply = ticket.public_reply
  updateForm.content = ''; updateForm.visibility = 'public'; reviewForm.group_id = rewardGroups.value[0]?.id || 0; reviewForm.validity_days = 1; reviewForm.review_note = ''
  showEditDialog.value = true
  await Promise.all([loadComments(ticket.id), loadUpdates(ticket.id), loadRewardIssues(ticket.id)])
}
function closeEdit() { showEditDialog.value = false; editingId.value = null }
async function loadComments(id: number) { try { commentsLoading.value = true; comments.value = await adminAPI.tickets.listComments(id) } catch (error) { console.error('Failed to load ticket comments', error) } finally { commentsLoading.value = false } }
async function loadUpdates(id: number) { try { updatesLoading.value = true; updates.value = await adminAPI.tickets.listUpdates(id) } catch (error) { console.error('Failed to load support ticket updates', error) } finally { updatesLoading.value = false } }
async function loadRewardIssues(id: number) { try { rewardHistoryLoading.value = true; rewardIssues.value = await adminAPI.tickets.listRewardIssues(id) } catch (error) { console.error('Failed to load reward issues', error) } finally { rewardHistoryLoading.value = false } }
async function saveTicket() { if (!editingId.value) return; try { saving.value = true; await adminAPI.tickets.update(editingId.value, { ...form }); appStore.showSuccess(t('admin.tickets.saveSuccess')); await loadTickets() } catch (error: any) { console.error('Failed to update support ticket', error); appStore.showError(error?.message || t('admin.tickets.saveFailed')) } finally { saving.value = false } }
async function submitUpdate() { if (!editingId.value || !updateForm.content.trim()) return; try { addingUpdate.value = true; await adminAPI.tickets.addUpdate(editingId.value, { ...updateForm }); updateForm.content = ''; appStore.showSuccess(t('admin.tickets.updateAdded')); await loadUpdates(editingId.value) } catch (error: any) { console.error('Failed to add support update', error); appStore.showError(error?.message || t('admin.tickets.addUpdateFailed')) } finally { addingUpdate.value = false } }
async function reviewSolution(commentId: number, approved: boolean) { if (!editingId.value) return; try { reviewingCommentId.value = commentId; const result = await adminAPI.tickets.reviewSolution(editingId.value, commentId, { approved, group_id: approved ? reviewForm.group_id : undefined, validity_days: approved ? reviewForm.validity_days : undefined, review_note: reviewForm.review_note }); if (result.redeem_code?.code) latestRewardCode.value = result.redeem_code.code; appStore.showSuccess(approved ? t('admin.tickets.rewardGenerated') : t('admin.tickets.reviewRejected')); await Promise.all([loadTickets(), loadComments(editingId.value), loadUpdates(editingId.value), loadRewardIssues(editingId.value)]) } catch (error: any) { console.error('Failed to review solution', error); appStore.showError(error?.message || t('admin.tickets.reviewFailed')) } finally { reviewingCommentId.value = null } }
function categoryLabel(category: string) { return t(`support.categories.${category}`) }
function statusLabel(status: string) { return status === 'in_progress' ? t('support.statuses.inProgress') : status === 'review_pending' ? t('support.statuses.reviewPending') : status === 'rewarded' ? t('support.statuses.rewarded') : t(`support.statuses.${status}`) }
function visibilityLabel(visibility: string) { return visibility === 'hidden' ? t('admin.tickets.visibilityHidden') : t('admin.tickets.visibilityPublic') }
function updateTitle(update: SupportTicketUpdate) { if (update.kind === 'created') return t('support.timeline.created'); if (update.kind === 'status') { const from = update.status_from ? statusLabel(update.status_from) : ''; const to = update.status_to ? statusLabel(update.status_to) : ''; return t('support.timeline.statusChanged', { from, to }) }; if (update.kind === 'reward') return t('support.timeline.rewardIssued'); return t('support.timeline.note') }
function categoryBadgeClass(category: string) { switch (category) { case 'account': return 'badge-blue'; case 'node': return 'badge-purple'; case 'billing': return 'badge-warning'; case 'feature': return 'badge-success'; case 'bounty': return 'badge-primary'; default: return 'badge-gray' } }
function statusBadgeClass(status: string) { switch (status) { case 'open': return 'badge-warning'; case 'in_progress': return 'badge-blue'; case 'review_pending': return 'badge-warning'; case 'rewarded': return 'badge-success'; case 'resolved': return 'badge-success'; case 'closed': return 'badge-gray'; default: return 'badge-gray' } }

onMounted(() => { loadTickets(); loadRewardGroups() })
</script>
