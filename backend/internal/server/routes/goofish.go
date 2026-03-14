package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
)

// RegisterGoofishRoutes 注册闲管家虚拟货源接口路由
func RegisterGoofishRoutes(r *gin.Engine, h *handler.Handlers, cfg *config.Config, maintenance gin.HandlerFunc) {
	if !cfg.Goofish.Enabled {
		return
	}

	goofish := r.Group("/goofish")
	goofish.Use(maintenance, middleware.GoofishSignAuth(cfg))
	{
		goofish.POST("/open/info", h.Goofish.GetOpenInfo)
		goofish.POST("/user/info", h.Goofish.GetUserInfo)
		goofish.GET("/goods/list", h.Goofish.SearchGoods)
		goofish.POST("/goods/list", h.Goofish.SearchGoods)
		goofish.POST("/goods/change/subscribe/list", h.Goofish.ListGoodsSubscriptions)
		goofish.POST("/goods/change/subscribe", h.Goofish.SubscribeGoodsChange)
		goofish.POST("/goods/change/unsubscribe", h.Goofish.UnsubscribeGoodsChange)
		goofish.POST("/order/purchase/create", h.Goofish.PurchaseCreate)
		goofish.POST("/order/card/create", h.Goofish.CreateCardOrder)
		goofish.POST("/order/detail", h.Goofish.QueryOrder)
		goofish.POST("/order/query", h.Goofish.QueryOrder)
		goofish.POST("/product/list", h.Goofish.ListProducts)
		goofish.POST("/product/detail", h.Goofish.GetProductDetail)
	}
}
