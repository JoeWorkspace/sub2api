package service

import (
	"context"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
)

type SupportTicketService struct {
	repo SupportTicketRepository
}

func NewSupportTicketService(repo SupportTicketRepository) *SupportTicketService {
	return &SupportTicketService{repo: repo}
}

type CreateSupportTicketInput struct {
	Title          string
	Category       string
	Content        string
	ReporterName   string
	ReporterEmail  string
	ReporterUserID *int64
	Visibility     string
}

type UpdateSupportTicketInput struct {
	Title         *string
	Category      *string
	Content       *string
	Status        *string
	Visibility    *string
	ReporterName  *string
	ReporterEmail *string
	PublicReply   *string
	ActorID       *int64
}

type AddSupportTicketUpdateInput struct {
	TicketID   int64
	Kind       string
	Visibility string
	Content    string
	StatusFrom *string
	StatusTo   *string
	CreatedBy  *int64
}

type RecordSupportTicketRewardIssueInput struct {
	TicketID        int64
	RedeemCodeID    int64
	GroupID         int64
	ValidityDays    int
	IssuedBy        int64
	RecipientUserID *int64
	RecipientEmail  string
	Note            string
}

type AddSupportTicketCommentInput struct {
	TicketID     int64
	AuthorUserID int64
	AuthorName   string
	AuthorEmail  string
	Content      string
}

type ReviewSupportTicketSolutionInput struct {
	TicketID   int64
	CommentID  int64
	Approved   bool
	ReviewerID int64
	ReviewNote string
}

func (s *SupportTicketService) CreatePublic(ctx context.Context, input *CreateSupportTicketInput) (*SupportTicket, error) {
	if input == nil {
		return nil, ErrSupportTicketInvalidInput
	}

	ticket := &SupportTicket{
		Title:          normalizeSupportTicketTitle(input.Title),
		Category:       normalizeSupportTicketCategory(input.Category),
		Content:        normalizeSupportTicketContent(input.Content),
		Status:         SupportTicketStatusOpen,
		Visibility:     normalizeSupportTicketVisibility(input.Visibility),
		ReporterName:   normalizeSupportTicketReporterName(input.ReporterName),
		ReporterEmail:  normalizeSupportTicketReporterEmail(input.ReporterEmail),
		ReporterUserID: input.ReporterUserID,
		PublicReply:    "",
	}

	if err := validateSupportTicket(ticket); err != nil {
		return nil, err
	}

	if err := s.repo.Create(ctx, ticket); err != nil {
		return nil, fmt.Errorf("create support ticket: %w", err)
	}
	_ = s.repo.CreateUpdate(ctx, &SupportTicketUpdate{
		TicketID:   ticket.ID,
		Kind:       SupportTicketUpdateKindCreated,
		Visibility: SupportTicketUpdateVisibilityPublic,
		Content:    "",
	})
	return ticket, nil
}

func (s *SupportTicketService) GetPublicByID(ctx context.Context, id int64) (*SupportTicket, error) {
	ticket, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !ticket.IsPublicVisible() {
		return nil, ErrSupportTicketNotFound
	}
	return ticket, nil
}

func (s *SupportTicketService) GetByID(ctx context.Context, id int64) (*SupportTicket, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *SupportTicketService) ListPublic(ctx context.Context, params pagination.PaginationParams, filters SupportTicketListFilters) ([]SupportTicket, *pagination.PaginationResult, error) {
	normalized, err := normalizeSupportTicketListFilters(filters, true)
	if err != nil {
		return nil, nil, err
	}
	return s.repo.ListPublic(ctx, params, normalized)
}

func (s *SupportTicketService) ListMine(ctx context.Context, actorUserID int64, params pagination.PaginationParams, filters SupportTicketListFilters) ([]SupportTicket, *pagination.PaginationResult, error) {
	if actorUserID <= 0 {
		return nil, nil, ErrSupportTicketInvalidInput
	}
	reporterUserID := actorUserID
	filters.ReporterUserID = &reporterUserID
	normalized, err := normalizeSupportTicketListFilters(filters, true)
	if err != nil {
		return nil, nil, err
	}
	return s.repo.ListPublic(ctx, params, normalized)
}

func (s *SupportTicketService) ListAdmin(ctx context.Context, params pagination.PaginationParams, filters SupportTicketListFilters) ([]SupportTicket, *pagination.PaginationResult, error) {
	normalized, err := normalizeSupportTicketListFilters(filters, false)
	if err != nil {
		return nil, nil, err
	}
	return s.repo.ListAdmin(ctx, params, normalized)
}

func (s *SupportTicketService) Update(ctx context.Context, id int64, input *UpdateSupportTicketInput) (*SupportTicket, error) {
	if input == nil {
		return nil, ErrSupportTicketInvalidInput
	}

	ticket, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	previousStatus := ticket.Status

	if input.Title != nil {
		ticket.Title = normalizeSupportTicketTitle(*input.Title)
	}
	if input.Category != nil {
		ticket.Category = normalizeSupportTicketCategory(*input.Category)
	}
	if input.Content != nil {
		ticket.Content = normalizeSupportTicketContent(*input.Content)
	}
	if input.Status != nil {
		ticket.Status = normalizeSupportTicketStatus(*input.Status)
	}
	if input.Visibility != nil {
		ticket.Visibility = normalizeSupportTicketVisibility(*input.Visibility)
	}
	if input.ReporterName != nil {
		ticket.ReporterName = normalizeSupportTicketReporterName(*input.ReporterName)
	}
	if input.ReporterEmail != nil {
		ticket.ReporterEmail = normalizeSupportTicketReporterEmail(*input.ReporterEmail)
	}
	if input.PublicReply != nil {
		ticket.PublicReply = normalizeSupportTicketReply(*input.PublicReply)
	}
	if input.ActorID != nil && *input.ActorID > 0 {
		ticket.UpdatedBy = input.ActorID
	}

	if err := validateSupportTicket(ticket); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, ticket); err != nil {
		return nil, fmt.Errorf("update support ticket: %w", err)
	}

	if previousStatus != ticket.Status {
		fromStatus := previousStatus
		toStatus := ticket.Status
		_ = s.repo.CreateUpdate(ctx, &SupportTicketUpdate{
			TicketID:   ticket.ID,
			Kind:       SupportTicketUpdateKindStatus,
			Visibility: SupportTicketUpdateVisibilityPublic,
			StatusFrom: &fromStatus,
			StatusTo:   &toStatus,
			CreatedBy:  input.ActorID,
		})
	}
	return ticket, nil
}

func (s *SupportTicketService) ListPublicUpdates(ctx context.Context, ticketID int64) ([]SupportTicketUpdate, error) {
	ticket, err := s.repo.GetByID(ctx, ticketID)
	if err != nil {
		return nil, err
	}
	if !ticket.IsPublicVisible() {
		return nil, ErrSupportTicketNotFound
	}
	return s.repo.ListUpdates(ctx, ticketID, SupportTicketUpdateVisibilityPublic)
}

func (s *SupportTicketService) ListAdminUpdates(ctx context.Context, ticketID int64) ([]SupportTicketUpdate, error) {
	if _, err := s.repo.GetByID(ctx, ticketID); err != nil {
		return nil, err
	}
	return s.repo.ListUpdates(ctx, ticketID, "")
}

func (s *SupportTicketService) AddUpdate(ctx context.Context, input *AddSupportTicketUpdateInput) (*SupportTicketUpdate, error) {
	if input == nil || input.TicketID <= 0 {
		return nil, ErrSupportTicketInvalidInput
	}
	if _, err := s.repo.GetByID(ctx, input.TicketID); err != nil {
		return nil, err
	}

	kind := strings.ToLower(strings.TrimSpace(input.Kind))
	if kind == "" {
		kind = SupportTicketUpdateKindNote
	}
	visibility := normalizeSupportTicketUpdateVisibility(input.Visibility)
	update := &SupportTicketUpdate{
		TicketID:   input.TicketID,
		Kind:       kind,
		Visibility: visibility,
		Content:    strings.TrimSpace(input.Content),
		StatusFrom: input.StatusFrom,
		StatusTo:   input.StatusTo,
		CreatedBy:  input.CreatedBy,
	}
	if err := validateSupportTicketUpdate(update); err != nil {
		return nil, err
	}
	if err := s.repo.CreateUpdate(ctx, update); err != nil {
		return nil, fmt.Errorf("create support ticket update: %w", err)
	}
	return update, nil
}

func (s *SupportTicketService) RecordRewardIssue(ctx context.Context, input *RecordSupportTicketRewardIssueInput) (*SupportTicketRewardIssue, error) {
	if input == nil || input.TicketID <= 0 || input.RedeemCodeID <= 0 || input.GroupID <= 0 || input.IssuedBy <= 0 {
		return nil, ErrSupportTicketInvalidInput
	}
	if _, err := s.repo.GetByID(ctx, input.TicketID); err != nil {
		return nil, err
	}

	issue := &SupportTicketRewardIssue{
		TicketID:        input.TicketID,
		RedeemCodeID:    input.RedeemCodeID,
		GroupID:         input.GroupID,
		ValidityDays:    input.ValidityDays,
		IssuedBy:        input.IssuedBy,
		RecipientUserID: input.RecipientUserID,
		RecipientEmail:  normalizeSupportTicketReporterEmail(input.RecipientEmail),
		Note:            strings.TrimSpace(input.Note),
	}
	if issue.ValidityDays <= 0 {
		issue.ValidityDays = 1
	}
	if issue.RecipientEmail == "" {
		return nil, ErrSupportTicketInvalidInput
	}
	if _, err := mail.ParseAddress(issue.RecipientEmail); err != nil {
		return nil, ErrSupportTicketInvalidInput
	}
	if err := s.repo.CreateRewardIssue(ctx, issue); err != nil {
		return nil, fmt.Errorf("create support ticket reward issue: %w", err)
	}
	_, _ = s.AddUpdate(ctx, &AddSupportTicketUpdateInput{
		TicketID:   input.TicketID,
		Kind:       SupportTicketUpdateKindReward,
		Visibility: SupportTicketUpdateVisibilityHidden,
		Content:    fmt.Sprintf("redeem_code_id=%d", input.RedeemCodeID),
		CreatedBy:  &input.IssuedBy,
	})
	return issue, nil
}

func (s *SupportTicketService) ListRewardIssues(ctx context.Context, ticketID int64) ([]SupportTicketRewardIssue, error) {
	if _, err := s.repo.GetByID(ctx, ticketID); err != nil {
		return nil, err
	}
	return s.repo.ListRewardIssues(ctx, ticketID)
}

func (s *SupportTicketService) AddComment(ctx context.Context, input *AddSupportTicketCommentInput) (*SupportTicketComment, error) {
	if input == nil || input.TicketID <= 0 || input.AuthorUserID <= 0 {
		return nil, ErrSupportTicketInvalidInput
	}
	ticket, err := s.repo.GetByID(ctx, input.TicketID)
	if err != nil {
		return nil, err
	}
	if !ticket.IsPublicVisible() {
		return nil, ErrSupportTicketNotFound
	}

	comment := &SupportTicketComment{
		TicketID:       input.TicketID,
		AuthorUserID:   input.AuthorUserID,
		AuthorName:     strings.TrimSpace(input.AuthorName),
		AuthorEmail:    normalizeSupportTicketReporterEmail(input.AuthorEmail),
		Content:        strings.TrimSpace(input.Content),
		SolutionStatus: SupportTicketCommentSolutionStatusNone,
		ReviewNote:     "",
	}
	if err := validateSupportTicketComment(comment); err != nil {
		return nil, err
	}
	if err := s.repo.CreateComment(ctx, comment); err != nil {
		return nil, fmt.Errorf("create support ticket comment: %w", err)
	}
	return comment, nil
}

func (s *SupportTicketService) ListComments(ctx context.Context, ticketID int64) ([]SupportTicketComment, error) {
	ticket, err := s.repo.GetByID(ctx, ticketID)
	if err != nil {
		return nil, err
	}
	if !ticket.IsPublicVisible() {
		return nil, ErrSupportTicketNotFound
	}
	return s.repo.ListComments(ctx, ticketID)
}

func (s *SupportTicketService) ListAdminComments(ctx context.Context, ticketID int64) ([]SupportTicketComment, error) {
	if _, err := s.repo.GetByID(ctx, ticketID); err != nil {
		return nil, err
	}
	return s.repo.ListComments(ctx, ticketID)
}

func (s *SupportTicketService) MarkCommentResolved(ctx context.Context, ticketID, commentID, actorUserID int64) (*SupportTicketComment, *SupportTicket, error) {
	ticket, err := s.repo.GetByID(ctx, ticketID)
	if err != nil {
		return nil, nil, err
	}
	if ticket.ReporterUserID == nil || *ticket.ReporterUserID != actorUserID {
		return nil, nil, ErrSupportTicketForbidden
	}
	comment, err := s.repo.GetCommentByID(ctx, ticketID, commentID)
	if err != nil {
		return nil, nil, err
	}

	if err := s.repo.ClearSelectedSolutions(ctx, ticketID); err != nil {
		return nil, nil, fmt.Errorf("clear previous selected solutions: %w", err)
	}

	now := time.Now()
	comment.SolutionStatus = SupportTicketCommentSolutionStatusPendingReview
	comment.MarkedByUserID = &actorUserID
	comment.MarkedAt = &now
	comment.ReviewedBy = nil
	comment.ReviewedAt = nil
	comment.ReviewNote = ""
	if err := s.repo.UpdateCommentSolutionReview(ctx, comment); err != nil {
		return nil, nil, fmt.Errorf("mark comment resolved: %w", err)
	}

	status := SupportTicketStatusReviewPending
	ticket.Status = status
	ticket.UpdatedBy = &actorUserID
	if err := s.repo.Update(ctx, ticket); err != nil {
		return nil, nil, fmt.Errorf("update ticket status to review_pending: %w", err)
	}
	_, _ = s.AddUpdate(ctx, &AddSupportTicketUpdateInput{
		TicketID:   ticketID,
		Kind:       SupportTicketUpdateKindStatus,
		Visibility: SupportTicketUpdateVisibilityPublic,
		StatusFrom: nil,
		StatusTo:   &status,
		CreatedBy:  &actorUserID,
		Content:    "reporter marked a community solution for admin review",
	})
	return comment, ticket, nil
}

func (s *SupportTicketService) MarkTicketUnresolved(ctx context.Context, ticketID, actorUserID int64) (*SupportTicket, error) {
	ticket, err := s.repo.GetByID(ctx, ticketID)
	if err != nil {
		return nil, err
	}
	if ticket.ReporterUserID == nil || *ticket.ReporterUserID != actorUserID {
		return nil, ErrSupportTicketForbidden
	}
	if ticket.Status == SupportTicketStatusRewarded || ticket.Status == SupportTicketStatusClosed {
		return nil, ErrSupportTicketForbidden
	}
	if err := s.repo.ClearSelectedSolutions(ctx, ticketID); err != nil {
		return nil, fmt.Errorf("clear selected solutions: %w", err)
	}

	status := SupportTicketStatusOpen
	ticket.Status = status
	ticket.UpdatedBy = &actorUserID
	if err := s.repo.Update(ctx, ticket); err != nil {
		return nil, fmt.Errorf("update ticket status to open: %w", err)
	}
	_, _ = s.AddUpdate(ctx, &AddSupportTicketUpdateInput{
		TicketID:   ticketID,
		Kind:       SupportTicketUpdateKindStatus,
		Visibility: SupportTicketUpdateVisibilityPublic,
		StatusTo:   &status,
		CreatedBy:  &actorUserID,
		Content:    "reporter marked the ticket as unresolved",
	})
	return ticket, nil
}

func (s *SupportTicketService) ReviewSolution(ctx context.Context, input *ReviewSupportTicketSolutionInput) (*SupportTicketComment, *SupportTicket, error) {
	if input == nil || input.TicketID <= 0 || input.CommentID <= 0 || input.ReviewerID <= 0 {
		return nil, nil, ErrSupportTicketInvalidInput
	}
	ticket, err := s.repo.GetByID(ctx, input.TicketID)
	if err != nil {
		return nil, nil, err
	}
	comment, err := s.repo.GetCommentByID(ctx, input.TicketID, input.CommentID)
	if err != nil {
		return nil, nil, err
	}
	if comment.SolutionStatus != SupportTicketCommentSolutionStatusPendingReview {
		return nil, nil, ErrSupportTicketInvalidInput
	}

	now := time.Now()
	comment.ReviewedBy = &input.ReviewerID
	comment.ReviewedAt = &now
	comment.ReviewNote = strings.TrimSpace(input.ReviewNote)

	if input.Approved {
		comment.SolutionStatus = SupportTicketCommentSolutionStatusApproved
		ticket.Status = SupportTicketStatusRewarded
	} else {
		comment.SolutionStatus = SupportTicketCommentSolutionStatusRejected
		ticket.Status = SupportTicketStatusOpen
	}
	ticket.UpdatedBy = &input.ReviewerID

	if err := s.repo.UpdateCommentSolutionReview(ctx, comment); err != nil {
		return nil, nil, fmt.Errorf("review solution comment: %w", err)
	}
	if err := s.repo.Update(ctx, ticket); err != nil {
		return nil, nil, fmt.Errorf("update ticket after review: %w", err)
	}

	toStatus := ticket.Status
	_, _ = s.AddUpdate(ctx, &AddSupportTicketUpdateInput{
		TicketID:   ticket.ID,
		Kind:       SupportTicketUpdateKindStatus,
		Visibility: SupportTicketUpdateVisibilityPublic,
		StatusTo:   &toStatus,
		CreatedBy:  &input.ReviewerID,
		Content:    comment.ReviewNote,
	})

	return comment, ticket, nil
}

func (s *SupportTicketService) GetSelectedComment(ctx context.Context, ticketID int64) (*SupportTicketComment, error) {
	if _, err := s.repo.GetByID(ctx, ticketID); err != nil {
		return nil, err
	}
	return s.repo.GetSelectedComment(ctx, ticketID)
}

func (s *SupportTicketService) GetCommentByID(ctx context.Context, ticketID, commentID int64) (*SupportTicketComment, error) {
	if _, err := s.repo.GetByID(ctx, ticketID); err != nil {
		return nil, err
	}
	return s.repo.GetCommentByID(ctx, ticketID, commentID)
}

func normalizeSupportTicketListFilters(filters SupportTicketListFilters, publicOnly bool) (SupportTicketListFilters, error) {
	out := SupportTicketListFilters{
		Status:   strings.TrimSpace(filters.Status),
		Category: strings.TrimSpace(filters.Category),
		Search:   strings.TrimSpace(filters.Search),
	}
	if filters.ReporterUserID != nil && *filters.ReporterUserID > 0 {
		reporterUserID := *filters.ReporterUserID
		out.ReporterUserID = &reporterUserID
	}

	if out.Status != "" {
		out.Status = normalizeSupportTicketStatus(out.Status)
		if !isValidSupportTicketStatus(out.Status) {
			return SupportTicketListFilters{}, ErrSupportTicketInvalidInput
		}
	}
	if out.Category != "" {
		out.Category = normalizeSupportTicketCategory(out.Category)
		if !isValidSupportTicketCategory(out.Category) {
			return SupportTicketListFilters{}, ErrSupportTicketInvalidInput
		}
	}
	if publicOnly {
		out.Visibility = SupportTicketVisibilityPublic
		return out, nil
	}

	out.Visibility = strings.TrimSpace(filters.Visibility)
	if out.Visibility != "" {
		out.Visibility = normalizeSupportTicketVisibility(out.Visibility)
		if !isValidSupportTicketVisibility(out.Visibility) {
			return SupportTicketListFilters{}, ErrSupportTicketInvalidInput
		}
	}
	return out, nil
}

func validateSupportTicket(ticket *SupportTicket) error {
	if ticket == nil {
		return ErrSupportTicketInvalidInput
	}
	if len(ticket.Title) < 4 || len(ticket.Title) > 160 {
		return ErrSupportTicketInvalidInput
	}
	if len(ticket.Content) < 10 || len(ticket.Content) > 20000 {
		return ErrSupportTicketInvalidInput
	}
	if len(ticket.ReporterName) < 2 || len(ticket.ReporterName) > 80 {
		return ErrSupportTicketInvalidInput
	}
	if len(ticket.PublicReply) > 20000 {
		return ErrSupportTicketInvalidInput
	}
	if !isValidSupportTicketCategory(ticket.Category) ||
		!isValidSupportTicketStatus(ticket.Status) ||
		!isValidSupportTicketVisibility(ticket.Visibility) {
		return ErrSupportTicketInvalidInput
	}
	if _, err := mail.ParseAddress(ticket.ReporterEmail); err != nil {
		return ErrSupportTicketInvalidInput
	}
	return nil
}

func normalizeSupportTicketTitle(value string) string {
	return strings.TrimSpace(value)
}

func normalizeSupportTicketCategory(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if normalized == "" {
		return SupportTicketCategoryOther
	}
	return normalized
}

func normalizeSupportTicketContent(value string) string {
	return strings.TrimSpace(value)
}

func normalizeSupportTicketVisibility(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if normalized == "" {
		return SupportTicketVisibilityPublic
	}
	return normalized
}

func normalizeSupportTicketReporterName(value string) string {
	return strings.TrimSpace(value)
}

func normalizeSupportTicketReporterEmail(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func normalizeSupportTicketReply(value string) string {
	return strings.TrimSpace(value)
}

func normalizeSupportTicketStatus(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if normalized == "" {
		return SupportTicketStatusOpen
	}
	return normalized
}

func isValidSupportTicketStatus(value string) bool {
	switch value {
	case SupportTicketStatusOpen, SupportTicketStatusInProgress, SupportTicketStatusReviewPending, SupportTicketStatusRewarded, SupportTicketStatusResolved, SupportTicketStatusClosed:
		return true
	default:
		return false
	}
}

func isValidSupportTicketVisibility(value string) bool {
	switch value {
	case SupportTicketVisibilityPublic, SupportTicketVisibilityHidden:
		return true
	default:
		return false
	}
}

func isValidSupportTicketCategory(value string) bool {
	switch value {
	case SupportTicketCategoryAccount,
		SupportTicketCategoryNode,
		SupportTicketCategoryBilling,
		SupportTicketCategoryFeature,
		SupportTicketCategoryBounty,
		SupportTicketCategoryOther:
		return true
	default:
		return false
	}
}

func normalizeSupportTicketUpdateVisibility(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if normalized == "" {
		return SupportTicketUpdateVisibilityPublic
	}
	return normalized
}

func validateSupportTicketUpdate(update *SupportTicketUpdate) error {
	if update == nil || update.TicketID <= 0 {
		return ErrSupportTicketInvalidInput
	}
	switch update.Kind {
	case SupportTicketUpdateKindCreated:
		return nil
	case SupportTicketUpdateKindStatus:
		if update.StatusTo == nil || !isValidSupportTicketStatus(*update.StatusTo) {
			return ErrSupportTicketInvalidInput
		}
		if update.StatusFrom != nil && !isValidSupportTicketStatus(*update.StatusFrom) {
			return ErrSupportTicketInvalidInput
		}
	case SupportTicketUpdateKindNote, SupportTicketUpdateKindReward:
		if trimmed := strings.TrimSpace(update.Content); trimmed == "" || len(trimmed) > 20000 {
			return ErrSupportTicketInvalidInput
		}
	default:
		return ErrSupportTicketInvalidInput
	}
	if update.Visibility != SupportTicketUpdateVisibilityPublic && update.Visibility != SupportTicketUpdateVisibilityHidden {
		return ErrSupportTicketInvalidInput
	}
	return nil
}

func validateSupportTicketComment(comment *SupportTicketComment) error {
	if comment == nil || comment.TicketID <= 0 || comment.AuthorUserID <= 0 {
		return ErrSupportTicketInvalidInput
	}
	if len(comment.AuthorName) < 2 || len(comment.AuthorName) > 80 {
		return ErrSupportTicketInvalidInput
	}
	if _, err := mail.ParseAddress(comment.AuthorEmail); err != nil {
		return ErrSupportTicketInvalidInput
	}
	if trimmed := strings.TrimSpace(comment.Content); trimmed == "" || len(trimmed) > 20000 {
		return ErrSupportTicketInvalidInput
	}
	return nil
}
