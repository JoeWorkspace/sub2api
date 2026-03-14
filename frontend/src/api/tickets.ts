import { apiClient } from './client'
import type {
  BasePaginationResponse,
  CreateSupportTicketCommentRequest,
  CreateSupportTicketRequest,
  PublicSupportTicket,
  SupportTicketComment,
  SupportTicketUpdate,
  SupportTicketCategory,
  SupportTicketStatus
} from '@/types'

export async function list(
  page: number = 1,
  pageSize: number = 12,
  filters?: {
    status?: SupportTicketStatus
    category?: SupportTicketCategory
    search?: string
  }
): Promise<BasePaginationResponse<PublicSupportTicket>> {
  const { data } = await apiClient.get<BasePaginationResponse<PublicSupportTicket>>('/tickets', {
    params: { page, page_size: pageSize, ...filters }
  })
  return data
}

export async function listMine(
  page: number = 1,
  pageSize: number = 12,
  filters?: {
    status?: SupportTicketStatus
    category?: SupportTicketCategory
    search?: string
  }
): Promise<BasePaginationResponse<PublicSupportTicket>> {
  const { data } = await apiClient.get<BasePaginationResponse<PublicSupportTicket>>('/tickets/me', {
    params: { page, page_size: pageSize, ...filters }
  })
  return data
}

export async function getById(id: number): Promise<PublicSupportTicket> {
  const { data } = await apiClient.get<PublicSupportTicket>(`/tickets/${id}`)
  return data
}

export async function listUpdates(id: number): Promise<SupportTicketUpdate[]> {
  const { data } = await apiClient.get<SupportTicketUpdate[]>(`/tickets/${id}/updates`)
  return data
}

export async function create(request: CreateSupportTicketRequest): Promise<PublicSupportTicket> {
  const { data } = await apiClient.post<PublicSupportTicket>('/tickets', request)
  return data
}

export async function createAuthenticated(request: CreateSupportTicketRequest): Promise<PublicSupportTicket> {
  const { data } = await apiClient.post<PublicSupportTicket>('/tickets/authenticated', request)
  return data
}

export async function listComments(id: number): Promise<SupportTicketComment[]> {
  const { data } = await apiClient.get<SupportTicketComment[]>(`/tickets/${id}/comments`)
  return data
}

export async function addComment(id: number, request: CreateSupportTicketCommentRequest): Promise<SupportTicketComment> {
  const { data } = await apiClient.post<SupportTicketComment>(`/tickets/${id}/comments`, request)
  return data
}

export async function markResolved(id: number, commentId: number): Promise<{
  comment: SupportTicketComment
  ticket: PublicSupportTicket
}> {
  const { data } = await apiClient.post(`/tickets/${id}/comments/${commentId}/mark-resolved`)
  return data
}

export async function markUnresolved(id: number): Promise<PublicSupportTicket> {
  const { data } = await apiClient.post<PublicSupportTicket>(`/tickets/${id}/mark-unresolved`)
  return data
}

const ticketsAPI = {
  list,
  listMine,
  getById,
  listUpdates,
  create,
  createAuthenticated,
  listComments,
  addComment,
  markResolved,
  markUnresolved
}

export default ticketsAPI
