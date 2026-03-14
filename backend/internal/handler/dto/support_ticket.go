package dto

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

type PublicSupportTicket struct {
	ID             int64     `json:"id"`
	Title          string    `json:"title"`
	Category       string    `json:"category"`
	Content        string    `json:"content"`
	Status         string    `json:"status"`
	ReporterName   string    `json:"reporter_name"`
	ReporterEmail  string    `json:"reporter_email"`
	ReporterUserID *int64    `json:"reporter_user_id,omitempty"`
	PublicReply    string    `json:"public_reply"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type AdminSupportTicket struct {
	ID             int64     `json:"id"`
	Title          string    `json:"title"`
	Category       string    `json:"category"`
	Content        string    `json:"content"`
	Status         string    `json:"status"`
	Visibility     string    `json:"visibility"`
	ReporterName   string    `json:"reporter_name"`
	ReporterEmail  string    `json:"reporter_email"`
	ReporterUserID *int64    `json:"reporter_user_id,omitempty"`
	PublicReply    string    `json:"public_reply"`
	UpdatedBy      *int64    `json:"updated_by,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type SupportTicketUpdate struct {
	ID         int64     `json:"id"`
	TicketID   int64     `json:"ticket_id"`
	Kind       string    `json:"kind"`
	Visibility string    `json:"visibility"`
	Content    string    `json:"content"`
	StatusFrom *string   `json:"status_from,omitempty"`
	StatusTo   *string   `json:"status_to,omitempty"`
	CreatedBy  *int64    `json:"created_by,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

type SupportTicketRewardIssue struct {
	ID              int64     `json:"id"`
	TicketID        int64     `json:"ticket_id"`
	RedeemCodeID    int64     `json:"redeem_code_id"`
	GroupID         int64     `json:"group_id"`
	ValidityDays    int       `json:"validity_days"`
	IssuedBy        int64     `json:"issued_by"`
	RecipientUserID *int64    `json:"recipient_user_id,omitempty"`
	RecipientEmail  string    `json:"recipient_email"`
	Note            string    `json:"note"`
	CreatedAt       time.Time `json:"created_at"`
}

type SupportTicketComment struct {
	ID             int64      `json:"id"`
	TicketID       int64      `json:"ticket_id"`
	AuthorUserID   int64      `json:"author_user_id"`
	AuthorName     string     `json:"author_name"`
	AuthorEmail    string     `json:"author_email"`
	Content        string     `json:"content"`
	SolutionStatus string     `json:"solution_status"`
	MarkedByUserID *int64     `json:"marked_by_user_id,omitempty"`
	MarkedAt       *time.Time `json:"marked_at,omitempty"`
	ReviewedBy     *int64     `json:"reviewed_by,omitempty"`
	ReviewedAt     *time.Time `json:"reviewed_at,omitempty"`
	ReviewNote     string     `json:"review_note"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func PublicSupportTicketFromService(ticket *service.SupportTicket) *PublicSupportTicket {
	if ticket == nil {
		return nil
	}
	return &PublicSupportTicket{
		ID:             ticket.ID,
		Title:          ticket.Title,
		Category:       ticket.Category,
		Content:        ticket.Content,
		Status:         ticket.Status,
		ReporterName:   ticket.ReporterName,
		ReporterEmail:  ticket.ReporterEmail,
		ReporterUserID: ticket.ReporterUserID,
		PublicReply:    ticket.PublicReply,
		CreatedAt:      ticket.CreatedAt,
		UpdatedAt:      ticket.UpdatedAt,
	}
}

func AdminSupportTicketFromService(ticket *service.SupportTicket) *AdminSupportTicket {
	if ticket == nil {
		return nil
	}
	return &AdminSupportTicket{
		ID:             ticket.ID,
		Title:          ticket.Title,
		Category:       ticket.Category,
		Content:        ticket.Content,
		Status:         ticket.Status,
		Visibility:     ticket.Visibility,
		ReporterName:   ticket.ReporterName,
		ReporterEmail:  ticket.ReporterEmail,
		ReporterUserID: ticket.ReporterUserID,
		PublicReply:    ticket.PublicReply,
		UpdatedBy:      ticket.UpdatedBy,
		CreatedAt:      ticket.CreatedAt,
		UpdatedAt:      ticket.UpdatedAt,
	}
}

func SupportTicketUpdateFromService(update *service.SupportTicketUpdate) *SupportTicketUpdate {
	if update == nil {
		return nil
	}
	return &SupportTicketUpdate{
		ID:         update.ID,
		TicketID:   update.TicketID,
		Kind:       update.Kind,
		Visibility: update.Visibility,
		Content:    update.Content,
		StatusFrom: update.StatusFrom,
		StatusTo:   update.StatusTo,
		CreatedBy:  update.CreatedBy,
		CreatedAt:  update.CreatedAt,
	}
}

func SupportTicketRewardIssueFromService(issue *service.SupportTicketRewardIssue) *SupportTicketRewardIssue {
	if issue == nil {
		return nil
	}
	return &SupportTicketRewardIssue{
		ID:              issue.ID,
		TicketID:        issue.TicketID,
		RedeemCodeID:    issue.RedeemCodeID,
		GroupID:         issue.GroupID,
		ValidityDays:    issue.ValidityDays,
		IssuedBy:        issue.IssuedBy,
		RecipientUserID: issue.RecipientUserID,
		RecipientEmail:  issue.RecipientEmail,
		Note:            issue.Note,
		CreatedAt:       issue.CreatedAt,
	}
}

func SupportTicketCommentFromService(comment *service.SupportTicketComment) *SupportTicketComment {
	if comment == nil {
		return nil
	}
	return &SupportTicketComment{
		ID:             comment.ID,
		TicketID:       comment.TicketID,
		AuthorUserID:   comment.AuthorUserID,
		AuthorName:     comment.AuthorName,
		AuthorEmail:    comment.AuthorEmail,
		Content:        comment.Content,
		SolutionStatus: comment.SolutionStatus,
		MarkedByUserID: comment.MarkedByUserID,
		MarkedAt:       comment.MarkedAt,
		ReviewedBy:     comment.ReviewedBy,
		ReviewedAt:     comment.ReviewedAt,
		ReviewNote:     comment.ReviewNote,
		CreatedAt:      comment.CreatedAt,
		UpdatedAt:      comment.UpdatedAt,
	}
}
