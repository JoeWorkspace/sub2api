import { apiClient } from '../client'
import type {
  AddSupportTicketUpdateRequest,
  AdminSupportTicket,
  BasePaginationResponse,
  GenerateSupportTicketRewardRequest,
  ReviewSupportTicketSolutionRequest,
  SupportTicketComment,
  SupportTicketRewardIssue,
  SupportTicketUpdate,
  SupportTicketCategory,
  SupportTicketStatus,
  SupportTicketVisibility,
  UpdateSupportTicketRequest
} from '@/types'

export async function list(
  page: number = 1,
  pageSize: number = 20,
  filters?: {
    status?: SupportTicketStatus
    category?: SupportTicketCategory
    visibility?: SupportTicketVisibility
    search?: string
  }
): Promise<BasePaginationResponse<AdminSupportTicket>> {
  const { data } = await apiClient.get<BasePaginationResponse<AdminSupportTicket>>('/admin/tickets', {
    params: { page, page_size: pageSize, ...filters }
  })
  return data
}

export async function getById(id: number): Promise<AdminSupportTicket> {
  const { data } = await apiClient.get<AdminSupportTicket>(`/admin/tickets/${id}`)
  return data
}

export async function update(id: number, request: UpdateSupportTicketRequest): Promise<AdminSupportTicket> {
  const { data } = await apiClient.put<AdminSupportTicket>(`/admin/tickets/${id}`, request)
  return data
}

export async function listUpdates(id: number): Promise<SupportTicketUpdate[]> {
  const { data } = await apiClient.get<SupportTicketUpdate[]>(`/admin/tickets/${id}/updates`)
  return data
}

export async function addUpdate(id: number, request: AddSupportTicketUpdateRequest): Promise<SupportTicketUpdate> {
  const { data } = await apiClient.post<SupportTicketUpdate>(`/admin/tickets/${id}/updates`, request)
  return data
}

export async function listRewardIssues(id: number): Promise<SupportTicketRewardIssue[]> {
  const { data } = await apiClient.get<SupportTicketRewardIssue[]>(`/admin/tickets/${id}/rewards`)
  return data
}

export async function generateReward(id: number, request: GenerateSupportTicketRewardRequest): Promise<{
  reward_issue: SupportTicketRewardIssue
  redeem_code: {
    id: number
    code: string
    type: string
    value: number
    status: string
    validity_days: number
    group_id: number | null
    created_at: string
  }
}> {
  const { data } = await apiClient.post(`/admin/tickets/${id}/rewards/redeem-code`, request)
  return data
}

export async function listComments(id: number): Promise<SupportTicketComment[]> {
  const { data } = await apiClient.get<SupportTicketComment[]>(`/admin/tickets/${id}/comments`)
  return data
}

export async function reviewSolution(
  id: number,
  commentId: number,
  request: ReviewSupportTicketSolutionRequest
): Promise<{
  comment: SupportTicketComment
  ticket: AdminSupportTicket
  reward_issue?: SupportTicketRewardIssue
  redeem_code?: {
    id: number
    code: string
    type: string
    value: number
    status: string
    validity_days: number
    group_id: number | null
    created_at: string
  }
}> {
  const { data } = await apiClient.post(`/admin/tickets/${id}/comments/${commentId}/review`, request)
  return data
}

const ticketsAPI = {
  list,
  getById,
  update,
  listComments,
  reviewSolution,
  listUpdates,
  addUpdate,
  listRewardIssues,
  generateReward
}

export default ticketsAPI
