package handler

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
	userService          *service.UserService
}

func NewSupportTicketHandler(supportTicketService *service.SupportTicketService, userService *service.UserService) *SupportTicketHandler {
	return &SupportTicketHandler{supportTicketService: supportTicketService, userService: userService}
}

type CreateSupportTicketRequest struct {
	Title         string `json:"title" binding:"required"`
	Category      string `json:"category" binding:"required"`
	Content       string `json:"content" binding:"required"`
	ReporterName  string `json:"reporter_name" binding:"required"`
	ReporterEmail string `json:"reporter_email" binding:"required"`
}

type CreateSupportTicketCommentRequest struct {
	Content string `json:"content" binding:"required"`
}

func (h *SupportTicketHandler) List(c *gin.Context) {
	page, pageSize := response.ParsePagination(c)
	params := pagination.PaginationParams{Page: page, PageSize: pageSize}

	items, paginationResult, err := h.supportTicketService.ListPublic(
		c.Request.Context(),
		params,
		service.SupportTicketListFilters{
			Status:   strings.TrimSpace(c.Query("status")),
			Category: strings.TrimSpace(c.Query("category")),
			Search:   strings.TrimSpace(c.Query("search")),
		},
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	out := make([]dto.PublicSupportTicket, 0, len(items))
	for i := range items {
		out = append(out, *dto.PublicSupportTicketFromService(&items[i]))
	}
	response.Paginated(c, out, paginationResult.Total, page, pageSize)
}

func (h *SupportTicketHandler) ListMine(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}

	page, pageSize := response.ParsePagination(c)
	params := pagination.PaginationParams{Page: page, PageSize: pageSize}

	items, paginationResult, err := h.supportTicketService.ListMine(
		c.Request.Context(),
		subject.UserID,
		params,
		service.SupportTicketListFilters{
			Status:   strings.TrimSpace(c.Query("status")),
			Category: strings.TrimSpace(c.Query("category")),
			Search:   strings.TrimSpace(c.Query("search")),
		},
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	out := make([]dto.PublicSupportTicket, 0, len(items))
	for i := range items {
		out = append(out, *dto.PublicSupportTicketFromService(&items[i]))
	}
	response.Paginated(c, out, paginationResult.Total, page, pageSize)
}

func (h *SupportTicketHandler) GetByID(c *gin.Context) {
	id, err := parsePositiveID(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid support ticket ID")
		return
	}

	item, err := h.supportTicketService.GetPublicByID(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.PublicSupportTicketFromService(item))
}

func (h *SupportTicketHandler) ListUpdates(c *gin.Context) {
	id, err := parsePositiveID(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid support ticket ID")
		return
	}

	items, err := h.supportTicketService.ListPublicUpdates(c.Request.Context(), id)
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

func (h *SupportTicketHandler) ListComments(c *gin.Context) {
	id, err := parsePositiveID(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid support ticket ID")
		return
	}
	items, err := h.supportTicketService.ListComments(c.Request.Context(), id)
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

func (h *SupportTicketHandler) Create(c *gin.Context) {
	var req CreateSupportTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	item, err := h.supportTicketService.CreatePublic(c.Request.Context(), &service.CreateSupportTicketInput{
		Title:         req.Title,
		Category:      req.Category,
		Content:       req.Content,
		ReporterName:  req.ReporterName,
		ReporterEmail: req.ReporterEmail,
		Visibility:    service.SupportTicketVisibilityPublic,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.PublicSupportTicketFromService(item))
}

func (h *SupportTicketHandler) CreateAuthenticated(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}
	user, err := h.userService.GetByID(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	var req CreateSupportTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	name := strings.TrimSpace(req.ReporterName)
	if name == "" {
		name = user.Username
		if name == "" {
			name = strings.Split(user.Email, "@")[0]
		}
	}
	item, err := h.supportTicketService.CreatePublic(c.Request.Context(), &service.CreateSupportTicketInput{
		Title:          req.Title,
		Category:       req.Category,
		Content:        req.Content,
		ReporterName:   name,
		ReporterEmail:  user.Email,
		ReporterUserID: &subject.UserID,
		Visibility:     service.SupportTicketVisibilityPublic,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.PublicSupportTicketFromService(item))
}

func (h *SupportTicketHandler) AddComment(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}
	user, err := h.userService.GetByID(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	ticketID, err := parsePositiveID(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid support ticket ID")
		return
	}
	var req CreateSupportTicketCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	name := user.Username
	if name == "" {
		name = strings.Split(user.Email, "@")[0]
	}
	comment, err := h.supportTicketService.AddComment(c.Request.Context(), &service.AddSupportTicketCommentInput{
		TicketID:     ticketID,
		AuthorUserID: subject.UserID,
		AuthorName:   name,
		AuthorEmail:  user.Email,
		Content:      req.Content,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.SupportTicketCommentFromService(comment))
}

func (h *SupportTicketHandler) MarkResolved(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}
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
	comment, ticket, err := h.supportTicketService.MarkCommentResolved(c.Request.Context(), ticketID, commentID, subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{
		"comment": dto.SupportTicketCommentFromService(comment),
		"ticket":  dto.PublicSupportTicketFromService(ticket),
	})
}

func (h *SupportTicketHandler) MarkUnresolved(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}
	ticketID, err := parsePositiveID(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid support ticket ID")
		return
	}
	ticket, err := h.supportTicketService.MarkTicketUnresolved(c.Request.Context(), ticketID, subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.PublicSupportTicketFromService(ticket))
}

func parsePositiveID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, strconv.ErrSyntax
	}
	return id, nil
}
