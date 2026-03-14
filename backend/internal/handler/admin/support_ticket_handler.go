package admin

import (
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

type SupportTicketHandler struct {
	supportTicketService *service.SupportTicketService
	adminService         service.AdminService
}

func NewSupportTicketHandler(supportTicketService *service.SupportTicketService, adminService service.AdminService) *SupportTicketHandler {
	return &SupportTicketHandler{supportTicketService: supportTicketService, adminService: adminService}
}

type UpdateSupportTicketRequest struct {
	Title         *string `json:"title"`
	Category      *string `json:"category"`
	Content       *string `json:"content"`
	Status        *string `json:"status" binding:"omitempty,oneof=open in_progress resolved closed"`
	Visibility    *string `json:"visibility" binding:"omitempty,oneof=public hidden"`
	ReporterName  *string `json:"reporter_name"`
	ReporterEmail *string `json:"reporter_email"`
	PublicReply   *string `json:"public_reply"`
}

type AddSupportTicketUpdateRequest struct {
	Content    string `json:"content" binding:"required"`
	Visibility string `json:"visibility" binding:"omitempty,oneof=public hidden"`
}

type GenerateSupportTicketRewardRequest struct {
	GroupID      int64  `json:"group_id" binding:"required,min=1"`
	ValidityDays int    `json:"validity_days" binding:"omitempty,min=1,max=36500"`
	Note         string `json:"note"`
}

type ReviewSupportTicketSolutionRequest struct {
	Approved     bool   `json:"approved"`
	GroupID      *int64 `json:"group_id"`
	ValidityDays int    `json:"validity_days" binding:"omitempty,min=1,max=36500"`
	ReviewNote   string `json:"review_note"`
}

func (h *SupportTicketHandler) List(c *gin.Context) {
	page, pageSize := response.ParsePagination(c)
	params := pagination.PaginationParams{Page: page, PageSize: pageSize}

	items, paginationResult, err := h.supportTicketService.ListAdmin(
		c.Request.Context(),
		params,
		service.SupportTicketListFilters{
			Status:     strings.TrimSpace(c.Query("status")),
			Category:   strings.TrimSpace(c.Query("category")),
			Visibility: strings.TrimSpace(c.Query("visibility")),
			Search:     strings.TrimSpace(c.Query("search")),
		},
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	out := make([]dto.AdminSupportTicket, 0, len(items))
	for i := range items {
		out = append(out, *dto.AdminSupportTicketFromService(&items[i]))
	}
	response.Paginated(c, out, paginationResult.Total, page, pageSize)
}

func (h *SupportTicketHandler) GetByID(c *gin.Context) {
	id, err := parsePositiveID(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid support ticket ID")
		return
	}

	item, err := h.supportTicketService.GetByID(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.AdminSupportTicketFromService(item))
}

func (h *SupportTicketHandler) Update(c *gin.Context) {
	id, err := parsePositiveID(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid support ticket ID")
		return
	}

	var req UpdateSupportTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}

	item, err := h.supportTicketService.Update(c.Request.Context(), id, &service.UpdateSupportTicketInput{
		Title:         req.Title,
		Category:      req.Category,
		Content:       req.Content,
		Status:        req.Status,
		Visibility:    req.Visibility,
		ReporterName:  req.ReporterName,
		ReporterEmail: req.ReporterEmail,
		PublicReply:   req.PublicReply,
		ActorID:       &subject.UserID,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.AdminSupportTicketFromService(item))
}

func (h *SupportTicketHandler) ListUpdates(c *gin.Context) {
	id, err := parsePositiveID(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid support ticket ID")
		return
	}

	items, err := h.supportTicketService.ListAdminUpdates(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := make([]dto.SupportTicketUpdate, 0, len(items))
	for i := range items {
		out = append(out, *dto.SupportTicketUpdateFromService(&items[i]))
	}
	response.Success(c, out)
}

func (h *SupportTicketHandler) AddUpdate(c *gin.Context) {
	id, err := parsePositiveID(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid support ticket ID")
		return
	}
	var req AddSupportTicketUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}
	item, err := h.supportTicketService.AddUpdate(c.Request.Context(), &service.AddSupportTicketUpdateInput{
		TicketID:   id,
		Kind:       service.SupportTicketUpdateKindNote,
		Visibility: req.Visibility,
		Content:    req.Content,
		CreatedBy:  &subject.UserID,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.SupportTicketUpdateFromService(item))
}

func (h *SupportTicketHandler) ListRewardIssues(c *gin.Context) {
	id, err := parsePositiveID(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid support ticket ID")
		return
	}
	items, err := h.supportTicketService.ListRewardIssues(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := make([]dto.SupportTicketRewardIssue, 0, len(items))
	for i := range items {
		out = append(out, *dto.SupportTicketRewardIssueFromService(&items[i]))
	}
	response.Success(c, out)
}

func (h *SupportTicketHandler) GenerateReward(c *gin.Context) {
	id, err := parsePositiveID(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid support ticket ID")
		return
	}
	var req GenerateSupportTicketRewardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}
	ticket, err := h.supportTicketService.GetByID(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	selectedComment, err := h.supportTicketService.GetSelectedComment(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if selectedComment == nil {
		response.BadRequest(c, "No selected solution comment found")
		return
	}
	validityDays := req.ValidityDays
	if validityDays <= 0 {
		validityDays = 1
	}
	codes, err := h.adminService.GenerateRedeemCodes(c.Request.Context(), &service.GenerateRedeemCodesInput{
		Count:        1,
		Type:         service.RedeemTypeSubscription,
		GroupID:      &req.GroupID,
		ValidityDays: validityDays,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if len(codes) == 0 {
		response.InternalError(c, "Failed to generate reward code")
		return
	}
	issue, err := h.supportTicketService.RecordRewardIssue(c.Request.Context(), &service.RecordSupportTicketRewardIssueInput{
		TicketID:        id,
		RedeemCodeID:    codes[0].ID,
		GroupID:         req.GroupID,
		ValidityDays:    validityDays,
		IssuedBy:        subject.UserID,
		RecipientUserID: &selectedComment.AuthorUserID,
		RecipientEmail:  selectedComment.AuthorEmail,
		Note:            req.Note,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{
		"reward_issue": dto.SupportTicketRewardIssueFromService(issue),
		"redeem_code":  dto.RedeemCodeFromServiceAdmin(&codes[0]),
		"ticket":       dto.AdminSupportTicketFromService(ticket),
	})
}

func (h *SupportTicketHandler) ListComments(c *gin.Context) {
	ticketID, err := parsePositiveID(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid support ticket ID")
		return
	}
	items, err := h.supportTicketService.ListAdminComments(c.Request.Context(), ticketID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := make([]dto.SupportTicketComment, 0, len(items))
	for i := range items {
		out = append(out, *dto.SupportTicketCommentFromService(&items[i]))
	}
	response.Success(c, out)
}

func (h *SupportTicketHandler) ReviewSolution(c *gin.Context) {
	ticketID, err := parsePositiveID(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid support ticket ID")
		return
	}
	commentID, err := parsePositiveID(c.Param("commentId"))
	if err != nil {
		response.BadRequest(c, "Invalid support ticket comment ID")
		return
	}
	var req ReviewSupportTicketSolutionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}

	if req.Approved {
		comment, err := h.supportTicketService.GetCommentByID(c.Request.Context(), ticketID, commentID)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		if comment.SolutionStatus != service.SupportTicketCommentSolutionStatusPendingReview {
			response.BadRequest(c, "Selected comment is not pending review")
			return
		}
		if req.GroupID == nil || *req.GroupID <= 0 {
			response.BadRequest(c, "group_id is required when approving and rewarding")
			return
		}
		validityDays := req.ValidityDays
		if validityDays <= 0 {
			validityDays = 1
		}
		codes, err := h.adminService.GenerateRedeemCodes(c.Request.Context(), &service.GenerateRedeemCodesInput{
			Count:        1,
			Type:         service.RedeemTypeSubscription,
			GroupID:      req.GroupID,
			ValidityDays: validityDays,
		})
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		if len(codes) == 0 {
			response.InternalError(c, "Failed to generate reward code")
			return
		}
		reviewedComment, ticket, err := h.supportTicketService.ReviewSolution(c.Request.Context(), &service.ReviewSupportTicketSolutionInput{
			TicketID:   ticketID,
			CommentID:  commentID,
			Approved:   true,
			ReviewerID: subject.UserID,
			ReviewNote: req.ReviewNote,
		})
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		issue, err := h.supportTicketService.RecordRewardIssue(c.Request.Context(), &service.RecordSupportTicketRewardIssueInput{
			TicketID:        ticketID,
			RedeemCodeID:    codes[0].ID,
			GroupID:         *req.GroupID,
			ValidityDays:    validityDays,
			IssuedBy:        subject.UserID,
			RecipientUserID: &reviewedComment.AuthorUserID,
			RecipientEmail:  reviewedComment.AuthorEmail,
			Note:            req.ReviewNote,
		})
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		response.Success(c, gin.H{
			"comment":      dto.SupportTicketCommentFromService(reviewedComment),
			"ticket":       dto.AdminSupportTicketFromService(ticket),
			"reward_issue": dto.SupportTicketRewardIssueFromService(issue),
			"redeem_code":  dto.RedeemCodeFromServiceAdmin(&codes[0]),
		})
		return
	}

	comment, ticket, err := h.supportTicketService.ReviewSolution(c.Request.Context(), &service.ReviewSupportTicketSolutionInput{
		TicketID:   ticketID,
		CommentID:  commentID,
		Approved:   false,
		ReviewerID: subject.UserID,
		ReviewNote: req.ReviewNote,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{
		"comment": dto.SupportTicketCommentFromService(comment),
		"ticket":  dto.AdminSupportTicketFromService(ticket),
	})
}

func parsePositiveID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, strconv.ErrSyntax
	}
	return id, nil
}
