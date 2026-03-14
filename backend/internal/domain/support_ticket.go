package domain

import (
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	SupportTicketStatusOpen          = "open"
	SupportTicketStatusInProgress    = "in_progress"
	SupportTicketStatusReviewPending = "review_pending"
	SupportTicketStatusRewarded      = "rewarded"
	SupportTicketStatusResolved      = "resolved"
	SupportTicketStatusClosed        = "closed"
)

const (
	SupportTicketVisibilityPublic = "public"
	SupportTicketVisibilityHidden = "hidden"
)

const (
	SupportTicketCategoryAccount = "account"
	SupportTicketCategoryNode    = "node"
	SupportTicketCategoryBilling = "billing"
	SupportTicketCategoryFeature = "feature"
	SupportTicketCategoryBounty  = "bounty"
	SupportTicketCategoryOther   = "other"
)

var (
	ErrSupportTicketNotFound     = infraerrors.NotFound("SUPPORT_TICKET_NOT_FOUND", "support ticket not found")
	ErrSupportTicketInvalidInput = infraerrors.BadRequest("SUPPORT_TICKET_INVALID_INPUT", "invalid support ticket input")
)

const (
	SupportTicketUpdateKindCreated = "created"
	SupportTicketUpdateKindStatus  = "status"
	SupportTicketUpdateKindNote    = "note"
	SupportTicketUpdateKindReward  = "reward"
)

const (
	SupportTicketUpdateVisibilityPublic = "public"
	SupportTicketUpdateVisibilityHidden = "hidden"
)

type SupportTicket struct {
	ID             int64
	Title          string
	Category       string
	Content        string
	Status         string
	Visibility     string
	ReporterName   string
	ReporterEmail  string
	ReporterUserID *int64
	PublicReply    string
	UpdatedBy      *int64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (t *SupportTicket) IsPublicVisible() bool {
	return t != nil && t.Visibility == SupportTicketVisibilityPublic
}

type SupportTicketUpdate struct {
	ID         int64
	TicketID   int64
	Kind       string
	Visibility string
	Content    string
	StatusFrom *string
	StatusTo   *string
	CreatedBy  *int64
	CreatedAt  time.Time
}

func (u *SupportTicketUpdate) IsPublicVisible() bool {
	return u != nil && u.Visibility == SupportTicketUpdateVisibilityPublic
}

type SupportTicketRewardIssue struct {
	ID              int64
	TicketID        int64
	RedeemCodeID    int64
	GroupID         int64
	ValidityDays    int
	IssuedBy        int64
	RecipientUserID *int64
	RecipientEmail  string
	Note            string
	CreatedAt       time.Time
}

const (
	SupportTicketCommentSolutionStatusNone          = "none"
	SupportTicketCommentSolutionStatusPendingReview = "pending_review"
	SupportTicketCommentSolutionStatusApproved      = "approved"
	SupportTicketCommentSolutionStatusRejected      = "rejected"
)

var (
	ErrSupportTicketCommentNotFound = infraerrors.NotFound("SUPPORT_TICKET_COMMENT_NOT_FOUND", "support ticket comment not found")
	ErrSupportTicketForbidden       = infraerrors.Forbidden("SUPPORT_TICKET_FORBIDDEN", "operation is not allowed for this support ticket")
)

type SupportTicketComment struct {
	ID             int64
	TicketID       int64
	AuthorUserID   int64
	AuthorName     string
	AuthorEmail    string
	Content        string
	SolutionStatus string
	MarkedByUserID *int64
	MarkedAt       *time.Time
	ReviewedBy     *int64
	ReviewedAt     *time.Time
	ReviewNote     string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (c *SupportTicketComment) IsPendingReview() bool {
	return c != nil && c.SolutionStatus == SupportTicketCommentSolutionStatusPendingReview
}
