package service

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/stretchr/testify/require"
)

type supportTicketRepoStub struct {
	lastCreated     *SupportTicket
	getByID         *SupportTicket
	lastListFilters SupportTicketListFilters
	lastListPage    pagination.PaginationParams
}

func (s *supportTicketRepoStub) Create(_ context.Context, ticket *SupportTicket) error {
	copy := *ticket
	copy.ID = 101
	s.lastCreated = &copy
	ticket.ID = copy.ID
	return nil
}

func (s *supportTicketRepoStub) GetByID(_ context.Context, _ int64) (*SupportTicket, error) {
	if s.getByID == nil {
		return nil, ErrSupportTicketNotFound
	}
	copy := *s.getByID
	return &copy, nil
}

func (s *supportTicketRepoStub) Update(_ context.Context, ticket *SupportTicket) error {
	copy := *ticket
	s.getByID = &copy
	return nil
}

func (s *supportTicketRepoStub) ListPublic(_ context.Context, params pagination.PaginationParams, filters SupportTicketListFilters) ([]SupportTicket, *pagination.PaginationResult, error) {
	s.lastListPage = params
	s.lastListFilters = filters
	return nil, nil, nil
}

func (s *supportTicketRepoStub) ListAdmin(_ context.Context, _ pagination.PaginationParams, _ SupportTicketListFilters) ([]SupportTicket, *pagination.PaginationResult, error) {
	return nil, nil, nil
}

func (s *supportTicketRepoStub) CreateUpdate(_ context.Context, _ *SupportTicketUpdate) error {
	return nil
}

func (s *supportTicketRepoStub) ListUpdates(_ context.Context, _ int64, _ string) ([]SupportTicketUpdate, error) {
	return nil, nil
}

func (s *supportTicketRepoStub) CreateRewardIssue(_ context.Context, _ *SupportTicketRewardIssue) error {
	return nil
}

func (s *supportTicketRepoStub) ListRewardIssues(_ context.Context, _ int64) ([]SupportTicketRewardIssue, error) {
	return nil, nil
}

func (s *supportTicketRepoStub) CreateComment(_ context.Context, _ *SupportTicketComment) error {
	return nil
}

func (s *supportTicketRepoStub) GetCommentByID(_ context.Context, _, _ int64) (*SupportTicketComment, error) {
	return nil, ErrSupportTicketCommentNotFound
}

func (s *supportTicketRepoStub) ListComments(_ context.Context, _ int64) ([]SupportTicketComment, error) {
	return nil, nil
}

func (s *supportTicketRepoStub) ClearSelectedSolutions(_ context.Context, _ int64) error {
	return nil
}

func (s *supportTicketRepoStub) UpdateCommentSolutionReview(_ context.Context, _ *SupportTicketComment) error {
	return nil
}

func (s *supportTicketRepoStub) GetSelectedComment(_ context.Context, _ int64) (*SupportTicketComment, error) {
	return nil, nil
}

func TestSupportTicketServiceCreatePublic(t *testing.T) {
	repo := &supportTicketRepoStub{}
	svc := NewSupportTicketService(repo)

	item, err := svc.CreatePublic(context.Background(), &CreateSupportTicketInput{
		Title:         "API key 使用报错",
		Category:      SupportTicketCategoryAccount,
		Content:       "我在客户端里调用接口时一直返回 401，希望帮忙看一下。",
		ReporterName:  "Alice",
		ReporterEmail: "alice@example.com",
	})

	require.NoError(t, err)
	require.NotNil(t, item)
	require.Equal(t, int64(101), item.ID)
	require.Equal(t, SupportTicketStatusOpen, item.Status)
	require.Equal(t, SupportTicketVisibilityPublic, item.Visibility)
	require.NotNil(t, repo.lastCreated)
}

func TestSupportTicketServiceGetPublicByIDHidesHiddenTicket(t *testing.T) {
	repo := &supportTicketRepoStub{
		getByID: &SupportTicket{
			ID:            7,
			Title:         "内部工单",
			Category:      SupportTicketCategoryOther,
			Content:       "hidden content",
			Status:        SupportTicketStatusOpen,
			Visibility:    SupportTicketVisibilityHidden,
			ReporterName:  "Alice",
			ReporterEmail: "alice@example.com",
		},
	}
	svc := NewSupportTicketService(repo)

	item, err := svc.GetPublicByID(context.Background(), 7)

	require.ErrorIs(t, err, ErrSupportTicketNotFound)
	require.Nil(t, item)
}

func TestSupportTicketServiceListMineUsesReporterScope(t *testing.T) {
	repo := &supportTicketRepoStub{}
	svc := NewSupportTicketService(repo)
	userID := int64(42)

	_, _, err := svc.ListMine(context.Background(), userID, pagination.PaginationParams{Page: 2, PageSize: 10}, SupportTicketListFilters{
		Status:   SupportTicketStatusOpen,
		Category: SupportTicketCategoryAccount,
		Search:   "oauth",
	})

	require.NoError(t, err)
	require.NotNil(t, repo.lastListFilters.ReporterUserID)
	require.Equal(t, userID, *repo.lastListFilters.ReporterUserID)
	require.Equal(t, SupportTicketVisibilityPublic, repo.lastListFilters.Visibility)
	require.Equal(t, SupportTicketStatusOpen, repo.lastListFilters.Status)
	require.Equal(t, SupportTicketCategoryAccount, repo.lastListFilters.Category)
	require.Equal(t, "oauth", repo.lastListFilters.Search)
}
