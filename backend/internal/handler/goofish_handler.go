package handler

import (
    "encoding/json"
    "log/slog"
    "net/http"
    "strconv"
    "strings"

    "github.com/Wei-Shaw/sub2api/internal/service"
    "github.com/gin-gonic/gin"
)

type goofishResponse struct {
    Code int         `json:"code"`
    Msg  string      `json:"msg"`
    Data interface{} `json:"data,omitempty"`
}

type GoofishHandler struct {
    goofishService *service.GoofishService
}

func NewGoofishHandler(goofishService *service.GoofishService) *GoofishHandler {
    return &GoofishHandler{goofishService: goofishService}
}

func (h *GoofishHandler) CreateCardOrder(c *gin.Context) {
    var req service.GoofishCardOrderRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        slog.Warn("闲管家下单请求参数错误", "error", err)
        c.JSON(http.StatusOK, goofishResponse{Code: 1200, Msg: "请求参数错误: " + err.Error()})
        return
    }
    if req.OrderNo == "" {
        c.JSON(http.StatusOK, goofishResponse{Code: 1200, Msg: "order_no 不能为空"})
        return
    }
    if req.ProductSKU <= 0 {
        slog.Warn("闲管家下单缺少 product_sku", "order_no", req.OrderNo, "goods_no", req.GoodsNo, "product_sku", req.ProductSKU)
        c.JSON(http.StatusOK, goofishResponse{Code: 1100, Msg: "product_sku 无效"})
        return
    }

    resp, err := h.goofishService.CreateCardOrder(c.Request.Context(), req)
    if err != nil {
        slog.Error("闲管家下单失败", "order_no", req.OrderNo, "product_sku", req.ProductSKU, "error", err)
        c.JSON(http.StatusOK, goofishResponse{Code: 1201, Msg: "下单失败: " + err.Error()})
        return
    }
    if req.NotifyURL != "" {
        if notifyErr := h.goofishService.NotifyOrderResult(c.Request.Context(), req.NotifyURL, resp); notifyErr != nil {
            slog.Error("闲管家订单通知回调失败", "order_no", req.OrderNo, "notify_url", req.NotifyURL, "error", notifyErr)
        }
    }

    c.JSON(http.StatusOK, goofishResponse{Code: 0, Msg: "OK", Data: resp})
}

func (h *GoofishHandler) QueryOrder(c *gin.Context) {
    var req service.GoofishOrderQueryRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusOK, goofishResponse{Code: 1200, Msg: "请求参数错误: " + err.Error()})
        return
    }
    if req.OrderNo == "" {
        c.JSON(http.StatusOK, goofishResponse{Code: 1200, Msg: "order_no 不能为空"})
        return
    }
    resp, err := h.goofishService.QueryOrder(c.Request.Context(), req.OrderNo)
    if err != nil {
        c.JSON(http.StatusOK, goofishResponse{Code: 1209, Msg: "查询失败: " + err.Error()})
        return
    }
    c.JSON(http.StatusOK, goofishResponse{Code: 0, Msg: "OK", Data: resp})
}

func (h *GoofishHandler) ListProducts(c *gin.Context) {
    products := h.goofishService.ListProducts(c.Request.Context())
    c.JSON(http.StatusOK, goofishResponse{Code: 0, Msg: "OK", Data: products})
}

func (h *GoofishHandler) GetProductDetail(c *gin.Context) {
    var req service.GoofishProductDetailRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusOK, goofishResponse{Code: 1100, Msg: "请求参数错误: " + err.Error()})
        return
    }
    resp, err := h.goofishService.GetProductDetail(c.Request.Context(), req)
    if err != nil {
        c.JSON(http.StatusOK, goofishResponse{Code: 1101, Msg: "查询失败: " + err.Error()})
        return
    }
    c.JSON(http.StatusOK, goofishResponse{Code: 0, Msg: "OK", Data: resp})
}

func (h *GoofishHandler) GetOpenInfo(c *gin.Context) {
    resp := h.goofishService.GetOpenInfo(c.Request.Context())
    c.JSON(http.StatusOK, goofishResponse{Code: 0, Msg: "OK", Data: resp})
}

func (h *GoofishHandler) GetUserInfo(c *gin.Context) {
    resp := h.goofishService.GetUserInfo(c.Request.Context())
    c.JSON(http.StatusOK, goofishResponse{Code: 0, Msg: "OK", Data: resp})
}

func (h *GoofishHandler) SearchGoods(c *gin.Context) {
    var req service.GoofishGoodsListRequest
    if c.Request.Method == http.MethodGet {
        if err := c.ShouldBindQuery(&req); err != nil {
            c.JSON(http.StatusOK, goofishResponse{Code: 1100, Msg: "请求参数错误: " + err.Error()})
            return
        }
    } else {
        _ = c.ShouldBindJSON(&req)
        if req.Keyword == "" {
            _ = c.ShouldBindQuery(&req)
        }
    }
    resp := h.goofishService.SearchGoods(c.Request.Context(), req)
    c.JSON(http.StatusOK, goofishResponse{Code: 0, Msg: "OK", Data: resp})
}

func (h *GoofishHandler) SubscribeGoodsChange(c *gin.Context) {
    body, err := c.GetRawData()
    if err == nil && len(body) > 0 {
        var raw map[string]interface{}
        if json.Unmarshal(body, &raw) == nil {
            externalProductSKU := firstInt64(raw, 0, "product_sku", "sku_id")
            configuredProductSKU := firstConfiguredSKU(raw)
            if externalProductSKU > 0 && configuredProductSKU > 0 {
                h.goofishService.BindExternalSKU(externalProductSKU, configuredProductSKU)
                slog.Info("闲管家商品规格映射已保存", "external_product_sku", externalProductSKU, "configured_product_sku", configuredProductSKU)
            } else {
                slog.Warn("闲管家商品绑定回调未提取到完整映射", "raw", raw)
            }
        }
    }
    c.JSON(http.StatusOK, goofishResponse{Code: 0, Msg: "OK", Data: gin.H{}})
}

func (h *GoofishHandler) ListGoodsSubscriptions(c *gin.Context) {
    items := h.goofishService.ListSubscriptions(c.Request.Context())
    c.JSON(http.StatusOK, goofishResponse{Code: 0, Msg: "OK", Data: gin.H{"list": items}})
}

func (h *GoofishHandler) UnsubscribeGoodsChange(c *gin.Context) {
    var raw map[string]interface{}
    _ = c.ShouldBindJSON(&raw)
    if len(raw) == 0 {
        _ = c.ShouldBindQuery(&raw)
    }
    productSKU := firstInt64(raw, 0, "product_sku", "sku_id")
    h.goofishService.RemoveSubscription(c.Request.Context(), productSKU)
    c.JSON(http.StatusOK, goofishResponse{Code: 0, Msg: "OK", Data: gin.H{}})
}

func (h *GoofishHandler) PurchaseCreate(c *gin.Context) {
    body, err := c.GetRawData()
    if err != nil {
        c.JSON(http.StatusOK, goofishResponse{Code: 1200, Msg: "读取请求失败: " + err.Error()})
        return
    }

    var raw map[string]interface{}
    if len(body) > 0 {
        if err := json.Unmarshal(body, &raw); err != nil {
            c.JSON(http.StatusOK, goofishResponse{Code: 1200, Msg: "请求参数错误: " + err.Error()})
            return
        }
    }

    req := service.GoofishCardOrderRequest{
        OrderNo:     firstString(raw, "order_no", "biz_order_no", "purchase_no", "out_order_no"),
        GoodsNo:     firstString(raw, "goods_no"),
        BuyQuantity: firstInt(raw, 1, "buy_quantity", "quantity", "num"),
        MaxAmount:   firstInt64(raw, 0, "max_amount", "order_amount", "amount"),
        NotifyURL:   firstString(raw, "notify_url"),
        BizOrderNo:  firstString(raw, "biz_order_no", "order_no"),
        ProductID:   firstInt64(raw, 0, "product_id"),
        ProductSKU:  firstInt64(raw, 0, "product_sku", "sku_id"),
        ItemID:      firstInt64(raw, 0, "item_id"),
    }
    if req.ProductSKU <= 0 && req.ProductID > 0 {
        req.ProductSKU = req.ProductID
    }
    req.ProductSKU = h.goofishService.ResolveMappedSKU(req.ProductSKU)

    if req.OrderNo == "" {
        c.JSON(http.StatusOK, goofishResponse{Code: 1200, Msg: "order_no 不能为空"})
        return
    }
    if req.ProductSKU <= 0 {
        c.JSON(http.StatusOK, goofishResponse{Code: 1100, Msg: "product_sku 无效"})
        return
    }

    resp, err := h.goofishService.CreateCardOrder(c.Request.Context(), req)
    if err != nil {
        slog.Error("闲管家兼容下单失败", "raw", raw, "error", err)
        c.JSON(http.StatusOK, goofishResponse{Code: 1201, Msg: "下单失败: " + err.Error()})
        return
    }
    if req.NotifyURL != "" {
        if notifyErr := h.goofishService.NotifyOrderResult(c.Request.Context(), req.NotifyURL, resp); notifyErr != nil {
            slog.Error("闲管家兼容下单通知回调失败", "order_no", req.OrderNo, "notify_url", req.NotifyURL, "error", notifyErr)
        }
    }

    c.JSON(http.StatusOK, goofishResponse{Code: 0, Msg: "OK", Data: resp})
}

func firstString(raw map[string]interface{}, keys ...string) string {
    for _, key := range keys {
        if val, ok := raw[key]; ok {
            switch v := val.(type) {
            case string:
                if v != "" {
                    return v
                }
            }
        }
    }
    return ""
}

func firstInt(raw map[string]interface{}, defaultValue int, keys ...string) int {
    for _, key := range keys {
        if val, ok := raw[key]; ok {
            switch v := val.(type) {
            case float64:
                if int(v) > 0 {
                    return int(v)
                }
            case int:
                if v > 0 {
                    return v
                }
            }
        }
    }
    return defaultValue
}

func firstInt64(raw map[string]interface{}, defaultValue int64, keys ...string) int64 {
    for _, key := range keys {
        if val, ok := raw[key]; ok {
            switch v := val.(type) {
            case float64:
                if int64(v) > 0 {
                    return int64(v)
                }
            case int64:
                if v > 0 {
                    return v
                }
            case int:
                if v > 0 {
                    return int64(v)
                }
            }
        }
    }
    return defaultValue
}

func firstConfiguredSKU(raw map[string]interface{}) int64 {
    if goodsNo := firstString(raw, "goods_no", "erp_goods_no", "source_goods_no"); goodsNo != "" {
        const prefix = "sku-"
        if strings.HasPrefix(goodsNo, prefix) {
            if val, err := strconv.ParseInt(strings.TrimPrefix(goodsNo, prefix), 10, 64); err == nil && val > 0 {
                return val
            }
        }
    }
    return firstInt64(raw, 0, "bind_product_sku", "target_product_sku", "configured_product_sku")
}
