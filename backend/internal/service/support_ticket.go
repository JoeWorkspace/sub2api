package service

import (
	"context"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
)

const (
	SupportTicketStatusOpen          = domain.SupportTicketStatusOpen
	SupportTicketStatusInProgress    = domain.SupportTicketStatusInProgress
	SupportTicketStatusReviewPending = domain.SupportTicketStatusReviewPending
	SupportTicketStatusRewarded      = domain.SupportTicketStatusRewarded
	SupportTicketStatusResolved      = domain.SupportTicketStatusResolved
	SupportTicketStatusClosed        = domain.SupportTicketStatusClosed
)

const (
	SupportTicketVisibilityPublic = domain.SupportTicketVisibilityPublic
	SupportTicketVisibilityHidden = domain.SupportTicketVisibilityHidden
)

const (
	SupportTicketCategoryAccount = domain.SupportTicketCategoryAccount
	SupportTicketCategoryNode    = domain.SupportTicketCategoryNode
	SupportTicketCategoryBilling = domain.SupportTicketCategoryBilling
	SupportTicketCategoryFeature = domain.SupportTicketCategoryFeature
	SupportTicketCategoryBounty  = domain.SupportTicketCategoryBounty
	SupportTicketCategoryOther   = domain.SupportTicketCategoryOther
)

var (
	ErrSupportTicketNotFound        = domain.ErrSupportTicketNotFound
	ErrSupportTicketInvalidInput    = domain.ErrSupportTicketInvalidInput
	ErrSupportTicketCommentNotFound = domain.ErrSupportTicketCommentNotFound
	ErrSupportTicketForbidden       = domain.ErrSupportTicketForbidden
)

type SupportTicket = domain.SupportTicket
type SupportTicketUpdate = domain.SupportTicketUpdate
type SupportTicketRewardIssue = domain.SupportTicketRewardIssue
type SupportTicketComment = domain.SupportTicketComment

const (
	SupportTicketUpdateKindCreated = domain.SupportTicketUpdateKindCreated
	SupportTicketUpdateKindStatus  = domain.SupportTicketUpdateKindStatus
	SupportTicketUpdateKindNote    = domain.SupportTicketUpdateKindNote
	SupportTicketUpdateKindReward  = domain.SupportTicketUpdateKindReward
)

const (
	SupportTicketUpdateVisibilityPublic = domain.SupportTicketUpdateVisibilityPublic
	SupportTicketUpdateVisibilityHidden = domain.SupportTicketUpdateVisibilityHidden
)

const (
	SupportTicketCommentSolutionStatusNone          = domain.SupportTicketCommentSolutionStatusNone
	SupportTicketCommentSolutionStatusPendingReview = domain.SupportTicketCommentSolutionStatusPendingReview
	SupportTicketCommentSolutionStatusApproved      = domain.SupportTicketCommentSolutionStatusApproved
	SupportTicketCommentSolutionStatusRejected      = domain.SupportTicketCommentSolutionStatusRejected
)

type SupportTicketListFilters struct {
	Status         string
	Category       string
	Visibility     string
	Search         string
	ReporterUserID *int64
}

type SupportTicketRepository interface {
	Create(ctx context.Context, ticket *SupportTicket) error
	GetByID(ctx context.Context, id int64) (*SupportTicket, error)
	Update(ctx context.Context, ticket *SupportTicket) error
	ListPublic(ctx context.Context, params pagination.PaginationParams, filters SupportTicketListFilters) ([]SupportTicket, *pagination.PaginationResult, error)
	ListAdmin(ctx context.Context, params pagination.PaginationParams, filters SupportTicketListFilters) ([]SupportTicket, *pagination.PaginationResult, error)
	CreateUpdate(ctx context.Context, update *SupportTicketUpdate) error
	ListUpdates(ctx context.Context, ticketID int64, visibility string) ([]SupportTicketUpdate, error)
	CreateRewardIssue(ctx context.Context, issue *SupportTicketRewardIssue) error
	ListRewardIssues(ctx context.Context, ticketID int64) ([]SupportTicketRewardIssue, error)
	CreateComment(ctx context.Context, comment *SupportTicketComment) error
	GetCommentByID(ctx context.Context, ticketID, commentID int64) (*SupportTicketComment, error)
	ListComments(ctx context.Context, ticketID int64) ([]SupportTicketComment, error)
	ClearSelectedSolutions(ctx context.Context, ticketID int64) error
	UpdateCommentSolutionReview(ctx context.Context, comment *SupportTicketComment) error
	GetSelectedComment(ctx context.Context, ticketID int64) (*SupportTicketComment, error)
}
