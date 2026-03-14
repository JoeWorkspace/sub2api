package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterSupportTicketRoutes(v1 *gin.RouterGroup, h *handler.Handlers, jwtAuth middleware.JWTAuthMiddleware, maintenance gin.HandlerFunc) {
	authenticated := v1.Group("/tickets")
	authenticated.Use(gin.HandlerFunc(jwtAuth), maintenance)
	{
		authenticated.GET("/me", h.SupportTicket.ListMine)
		authenticated.GET("", h.SupportTicket.List)
		authenticated.GET("/:id", h.SupportTicket.GetByID)
		authenticated.GET("/:id/updates", h.SupportTicket.ListUpdates)
		authenticated.GET("/:id/comments", h.SupportTicket.ListComments)
		authenticated.POST("/authenticated", h.SupportTicket.CreateAuthenticated)
		authenticated.POST("/:id/comments", h.SupportTicket.AddComment)
		authenticated.POST("/:id/comments/:commentId/mark-resolved", h.SupportTicket.MarkResolved)
		authenticated.POST("/:id/mark-unresolved", h.SupportTicket.MarkUnresolved)
	}
}

func registerSupportTicketRoutes(admin *gin.RouterGroup, h *handler.Handlers) {
	tickets := admin.Group("/tickets")
	{
		tickets.GET("", h.Admin.SupportTicket.List)
		tickets.GET("/:id", h.Admin.SupportTicket.GetByID)
		tickets.GET("/:id/updates", h.Admin.SupportTicket.ListUpdates)
		tickets.POST("/:id/updates", h.Admin.SupportTicket.AddUpdate)
		tickets.GET("/:id/comments", h.Admin.SupportTicket.ListComments)
		tickets.POST("/:id/comments/:commentId/review", h.Admin.SupportTicket.ReviewSolution)
		tickets.GET("/:id/rewards", h.Admin.SupportTicket.ListRewardIssues)
		tickets.POST("/:id/rewards/redeem-code", h.Admin.SupportTicket.GenerateReward)
		tickets.PUT("/:id", h.Admin.SupportTicket.Update)
	}
}
