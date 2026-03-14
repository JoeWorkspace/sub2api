package middleware

import (
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// MaintenanceMode blocks requests when global maintenance mode is enabled.
// If allowAdmin is true, requests with an authenticated admin role in gin context are allowed through.
func MaintenanceMode(settingService *service.SettingService, allowAdmin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if settingService == nil {
			c.Next()
			return
		}

		state, err := settingService.GetMaintenanceState(c.Request.Context())
		if err != nil || state == nil || !state.Enabled {
			c.Next()
			return
		}

		if allowAdmin {
			if role, ok := GetUserRoleFromContext(c); ok && role == service.RoleAdmin {
				c.Next()
				return
			}
		}

		message := strings.TrimSpace(state.Message)
		if message == "" {
			message = "Service is temporarily unavailable due to maintenance"
		}
		AbortWithError(c, http.StatusServiceUnavailable, "MAINTENANCE_MODE", message)
	}
}
