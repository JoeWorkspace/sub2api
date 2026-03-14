package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
)

type GoofishCardOrderRequest struct {
	OrderNo     string `json:"order_no"`
	GoodsNo     string `json:"goods_no"`
	BuyQuantity int    `json:"buy_quantity"`
	MaxAmount   int64  `json:"max_amount"`
	NotifyURL   string `json:"notify_url"`
	BizOrderNo  string `json:"biz_order_no"`
	ProductID   int64  `json:"product_id"`
	ProductSKU  int64  `json:"product_sku"`
	ItemID      int64  `json:"item_id"`
}

type GoofishOrderQueryRequest struct {
	OrderNo string `json:"order_no"`
}

type GoofishProductDetailRequest struct {
	GoodsNo   string `json:"goods_no"`
	ProductID int64  `json:"product_id"`
}

type GoofishGoodsListRequest struct {
	Keyword   string `json:"keyword" form:"keyword"`
	GoodsType int    `json:"goods_type" form:"goods_type"`
}

type GoofishTicketItem struct {
	CardNo  string `json:"card_no"`
	CardPwd string `json:"card_pwd"`
}

type GoofishOrderData struct {
	OrderNo     string              `json:"order_no"`
	OutOrderNo  string              `json:"out_order_no"`
	OrderStatus int                 `json:"order_status"`
	OrderAmount int64               `json:"order_amount"`
	GoodsName   string              `json:"goods_name"`
	OrderTime   int64               `json:"order_time"`
	EndTime     int64               `json:"end_time"`
	CardItems   []GoofishTicketItem `json:"card_items,omitempty"`
	TicketItems []GoofishTicketItem `json:"ticket_items,omitempty"`
	Remark      string              `json:"remark,omitempty"`
}

type GoofishProductInfo struct {
	GoodsNo    string  `json:"goods_no"`
	Name       string  `json:"name"`
	Quota      float64 `json:"quota"`
	ExpiryDays int     `json:"expiry_days"`
}

type GoofishGoodsItem struct {
	GoodsNo    string  `json:"goods_no"`
	GoodsName  string  `json:"goods_name"`
	Name       string  `json:"name,omitempty"`
	ProductID  int64   `json:"product_id"`
	ProductSKU int64   `json:"product_sku"`
	Quota      float64 `json:"quota,omitempty"`
	ExpiryDays int     `json:"expiry_days,omitempty"`
}

type GoofishGoodsListData struct {
	List []GoofishGoodsItem `json:"list"`
}

type GoofishGoodsSubscriptionItem struct {
	ProductSKU           int64  `json:"product_sku"`
	ConfiguredProductSKU int64  `json:"configured_product_sku,omitempty"`
	GoodsNo              string `json:"goods_no,omitempty"`
	GoodsName            string `json:"goods_name,omitempty"`
}

type GoofishOpenInfo struct {
	AppID int64 `json:"app_id"`
}

type GoofishUserInfo struct {
	Balance int64 `json:"balance"`
}

type goofishSubscriptionEntry struct {
	ExternalProductSKU   int64
	ConfiguredProductSKU int64
	GoodsNo              string
	GoodsName            string
}

type goofishNotifyPayload struct {
	Code int               `json:"code"`
	Msg  string            `json:"msg"`
	Data *GoofishOrderData `json:"data"`
}

type goofishOrderEntry struct {
	OutOrderNo  string
	RedeemCode  string
	OrderNo     string
	ProductSKU  int64
	SKUName     string
	OrderAmount int64
	CreatedAt   time.Time
	TicketItems []GoofishTicketItem
}

type GoofishService struct {
	cfg           *config.Config
	redeemRepo    RedeemCodeRepository
	orders        sync.Map
	skuMappings   sync.Map
	subscriptions sync.Map
	orderSeq      int64
	orderSeqMu    sync.Mutex
}

func NewGoofishService(cfg *config.Config, redeemRepo RedeemCodeRepository) *GoofishService {
	return &GoofishService{cfg: cfg, redeemRepo: redeemRepo}
}

func (s *GoofishService) CreateCardOrder(ctx context.Context, req GoofishCardOrderRequest) (*GoofishOrderData, error) {
	var sku *config.GoofishSKU
	var err error

	if strings.TrimSpace(req.GoodsNo) != "" {
		sku, err = s.findSKUByGoodsNo(req.GoodsNo)
		if err == nil {
			req.ProductSKU = sku.ProductSKU
		}
	}
	if sku == nil {
		sku, err = s.findSKU(req.ProductSKU)
		if err != nil {
			return nil, err
		}
	}

	if val, loaded := s.orders.Load(req.OrderNo); loaded {
		entry := val.(goofishOrderEntry)
		return &GoofishOrderData{
			OrderNo:     entry.OrderNo,
			OutOrderNo:  entry.OutOrderNo,
			OrderStatus: 20,
			OrderAmount: entry.OrderAmount,
			GoodsName:   entry.SKUName,
			OrderTime:   entry.CreatedAt.Unix(),
			EndTime:     entry.CreatedAt.Unix(),
			CardItems:   entry.TicketItems,
			TicketItems: entry.TicketItems,
		}, nil
	}

	quantity := req.BuyQuantity
	if quantity <= 0 {
		quantity = 1
	}

	outOrderNo := s.generateOutOrderNo()
	now := time.Now()
	ticketItems := make([]GoofishTicketItem, 0, quantity)
	redeemCodes := make([]string, 0, quantity)
	for index := 0; index < quantity; index++ {
		redeemCode, createErr := s.createRedeemCode(ctx, sku, req.OrderNo)
		if createErr != nil {
			slog.Error("闲管家创建兑换码失败", "order_no", req.OrderNo, "product_sku", req.ProductSKU, "iteration", index, "error", createErr)
			return nil, fmt.Errorf("创建兑换码失败: %w", createErr)
		}
		redeemCodes = append(redeemCodes, redeemCode.Code)
		ticketItems = append(ticketItems, GoofishTicketItem{CardNo: "兑换码", CardPwd: redeemCode.Code})
		slog.Info("闲管家订单创建兑换码成功", "order_no", req.OrderNo, "out_order_no", outOrderNo, "product_sku", req.ProductSKU, "sku_name", sku.Name, "redeem_type", redeemCode.Type, "redeem_code_id", redeemCode.ID)
	}

	entry := goofishOrderEntry{
		OutOrderNo:  outOrderNo,
		RedeemCode:  strings.Join(redeemCodes, ","),
		OrderNo:     req.OrderNo,
		ProductSKU:  req.ProductSKU,
		SKUName:     sku.Name,
		OrderAmount: req.MaxAmount,
		CreatedAt:   now,
		TicketItems: ticketItems,
	}
	s.orders.Store(req.OrderNo, entry)

	return &GoofishOrderData{
		OrderNo:     req.OrderNo,
		OutOrderNo:  outOrderNo,
		OrderStatus: 20,
		OrderAmount: req.MaxAmount,
		GoodsName:   sku.Name,
		OrderTime:   now.Unix(),
		EndTime:     now.Unix(),
		CardItems:   ticketItems,
		TicketItems: ticketItems,
	}, nil
}

func (s *GoofishService) createRedeemCode(ctx context.Context, sku *config.GoofishSKU, orderNo string) (*RedeemCode, error) {
	if s.redeemRepo == nil {
		return nil, fmt.Errorf("redeem repository is not configured")
	}

	codeValue, err := GenerateRedeemCode()
	if err != nil {
		return nil, fmt.Errorf("generate redeem code: %w", err)
	}

	redeemCode := &RedeemCode{
		Code:   codeValue,
		Status: StatusUnused,
		Notes:  fmt.Sprintf("Goofish order=%s sku=%d %s", orderNo, sku.ProductSKU, sku.Name),
	}

	switch sku.ResolveRedeemType() {
	case config.GoofishRedeemTypeSubscription:
		if sku.GroupID == nil || *sku.GroupID <= 0 {
			return nil, fmt.Errorf("规格未配置 group_id，无法生成订阅兑换码: product_sku=%d", sku.ProductSKU)
		}
		if sku.ExpiryDays <= 0 {
			return nil, fmt.Errorf("订阅兑换码必须配置 expiry_days: product_sku=%d", sku.ProductSKU)
		}
		redeemCode.Type = RedeemTypeSubscription
		redeemCode.Value = sku.TotalQuota()
		redeemCode.GroupID = sku.GroupID
		redeemCode.ValidityDays = sku.ExpiryDays
	case config.GoofishRedeemTypeBalance:
		value := sku.Quota
		if value <= 0 {
			value = sku.TotalQuota()
		}
		if value <= 0 {
			return nil, fmt.Errorf("余额兑换码额度配置无效: product_sku=%d", sku.ProductSKU)
		}
		redeemCode.Type = RedeemTypeBalance
		redeemCode.Value = value
	default:
		return nil, fmt.Errorf("不支持的兑换码类型: product_sku=%d type=%s", sku.ProductSKU, sku.ResolveRedeemType())
	}

	if err := s.redeemRepo.Create(ctx, redeemCode); err != nil {
		return nil, fmt.Errorf("create redeem code: %w", err)
	}

	return redeemCode, nil
}

func (s *GoofishService) QueryOrder(ctx context.Context, orderNo string) (*GoofishOrderData, error) {
	_ = ctx
	val, ok := s.orders.Load(orderNo)
	if !ok {
		return nil, fmt.Errorf("订单不存在: %s", orderNo)
	}
	entry := val.(goofishOrderEntry)
	return &GoofishOrderData{
		OrderNo:     entry.OrderNo,
		OutOrderNo:  entry.OutOrderNo,
		OrderStatus: 20,
		OrderAmount: entry.OrderAmount,
		GoodsName:   entry.SKUName,
		OrderTime:   entry.CreatedAt.Unix(),
		EndTime:     entry.CreatedAt.Unix(),
		CardItems:   entry.TicketItems,
		TicketItems: entry.TicketItems,
	}, nil
}

func (s *GoofishService) ListProducts(ctx context.Context) []GoofishProductInfo {
	_ = ctx
	skus := s.cfg.Goofish.SKUs
	products := make([]GoofishProductInfo, 0, len(skus))
	for _, sku := range skus {
		products = append(products, GoofishProductInfo{
			GoodsNo:    fmt.Sprintf("sku-%d", sku.ProductSKU),
			Name:       sku.Name,
			Quota:      sku.TotalQuota(),
			ExpiryDays: sku.ExpiryDays,
		})
	}
	return products
}

func (s *GoofishService) GetProductDetail(ctx context.Context, req GoofishProductDetailRequest) (*GoofishProductInfo, error) {
	_ = ctx
	if strings.TrimSpace(req.GoodsNo) != "" {
		if sku, err := s.findSKUByGoodsNo(req.GoodsNo); err == nil {
			return &GoofishProductInfo{GoodsNo: fmt.Sprintf("sku-%d", sku.ProductSKU), Name: sku.Name, Quota: sku.TotalQuota(), ExpiryDays: sku.ExpiryDays}, nil
		}
	}
	if req.ProductID > 0 {
		for _, sku := range s.cfg.Goofish.SKUs {
			if sku.ProductSKU == req.ProductID {
				return &GoofishProductInfo{GoodsNo: fmt.Sprintf("sku-%d", sku.ProductSKU), Name: sku.Name, Quota: sku.TotalQuota(), ExpiryDays: sku.ExpiryDays}, nil
			}
		}
	}
	return nil, fmt.Errorf("商品不存在: goods_no=%s, product_id=%d", req.GoodsNo, req.ProductID)
}

func (s *GoofishService) SearchGoods(ctx context.Context, req GoofishGoodsListRequest) *GoofishGoodsListData {
	_ = ctx
	keyword := strings.TrimSpace(strings.ToLower(req.Keyword))
	items := make([]GoofishGoodsItem, 0, len(s.cfg.Goofish.SKUs))
	for _, sku := range s.cfg.Goofish.SKUs {
		goodsNo := fmt.Sprintf("sku-%d", sku.ProductSKU)
		if keyword != "" {
			if !strings.Contains(strings.ToLower(sku.Name), keyword) && !strings.Contains(strings.ToLower(goodsNo), keyword) && !strings.Contains(strconv.FormatInt(sku.ProductSKU, 10), keyword) {
				continue
			}
		}
		items = append(items, GoofishGoodsItem{GoodsNo: goodsNo, GoodsName: sku.Name, Name: sku.Name, ProductID: sku.ProductSKU, ProductSKU: sku.ProductSKU, Quota: sku.TotalQuota(), ExpiryDays: sku.ExpiryDays})
	}
	return &GoofishGoodsListData{List: items}
}

func (s *GoofishService) BindExternalSKU(externalProductSKU, configuredProductSKU int64) {
	if externalProductSKU <= 0 || configuredProductSKU <= 0 {
		return
	}
	s.skuMappings.Store(externalProductSKU, configuredProductSKU)
	entry := goofishSubscriptionEntry{ExternalProductSKU: externalProductSKU, ConfiguredProductSKU: configuredProductSKU, GoodsNo: fmt.Sprintf("sku-%d", configuredProductSKU)}
	if sku, err := s.findSKU(configuredProductSKU); err == nil {
		entry.GoodsName = sku.Name
	}
	s.subscriptions.Store(externalProductSKU, entry)
}

func (s *GoofishService) ResolveMappedSKU(productSKU int64) int64 {
	if productSKU <= 0 {
		return 0
	}
	if val, ok := s.skuMappings.Load(productSKU); ok {
		if mapped, ok := val.(int64); ok && mapped > 0 {
			return mapped
		}
	}
	return productSKU
}

func (s *GoofishService) ListSubscriptions(ctx context.Context) []GoofishGoodsSubscriptionItem {
	_ = ctx
	items := make([]GoofishGoodsSubscriptionItem, 0)
	s.subscriptions.Range(func(_, value any) bool {
		entry, ok := value.(goofishSubscriptionEntry)
		if !ok {
			return true
		}
		items = append(items, GoofishGoodsSubscriptionItem{ProductSKU: entry.ExternalProductSKU, ConfiguredProductSKU: entry.ConfiguredProductSKU, GoodsNo: entry.GoodsNo, GoodsName: entry.GoodsName})
		return true
	})
	return items
}

func (s *GoofishService) RemoveSubscription(ctx context.Context, productSKU int64) {
	_ = ctx
	if productSKU <= 0 {
		return
	}
	s.skuMappings.Delete(productSKU)
	s.subscriptions.Delete(productSKU)
}

func (s *GoofishService) GetOpenInfo(ctx context.Context) *GoofishOpenInfo {
	_ = ctx
	appID, _ := strconv.ParseInt(s.cfg.Goofish.AppID, 10, 64)
	return &GoofishOpenInfo{AppID: appID}
}

func (s *GoofishService) GetUserInfo(ctx context.Context) *GoofishUserInfo {
	_ = ctx
	return &GoofishUserInfo{Balance: 99999999}
}

func (s *GoofishService) NotifyOrderResult(ctx context.Context, notifyURL string, order *GoofishOrderData) error {
	notifyURL = strings.TrimSpace(notifyURL)
	if notifyURL == "" || order == nil {
		return nil
	}
	payload := goofishNotifyPayload{Code: 0, Msg: "OK", Data: order}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal notify payload: %w", err)
	}
	reqCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, notifyURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build notify request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("post notify url: %w", err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("notify status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	slog.Info("闲管家订单通知回调成功", "notify_url", notifyURL, "order_no", order.OrderNo, "status_code", resp.StatusCode)
	return nil
}

func (s *GoofishService) findSKUByGoodsNo(goodsNo string) (*config.GoofishSKU, error) {
	goodsNo = strings.TrimSpace(goodsNo)
	if goodsNo == "" {
		return nil, fmt.Errorf("goods_no 为空")
	}
	const prefix = "sku-"
	if strings.HasPrefix(goodsNo, prefix) {
		if productSKU, err := strconv.ParseInt(strings.TrimPrefix(goodsNo, prefix), 10, 64); err == nil {
			return s.findSKU(productSKU)
		}
	}
	for i := range s.cfg.Goofish.SKUs {
		if s.cfg.Goofish.SKUs[i].Name == goodsNo {
			return &s.cfg.Goofish.SKUs[i], nil
		}
	}
	return nil, fmt.Errorf("未找到 goods_no 对应规格: %s", goodsNo)
}

func (s *GoofishService) findSKU(productSKU int64) (*config.GoofishSKU, error) {
	for index := range s.cfg.Goofish.SKUs {
		if s.cfg.Goofish.SKUs[index].ProductSKU == productSKU {
			return &s.cfg.Goofish.SKUs[index], nil
		}
	}
	return nil, fmt.Errorf("未配置的规格ID: product_sku=%d, 请在 config.yaml goofish.skus 中添加此规格配置", productSKU)
}

func (s *GoofishService) buildKeyName(sku *config.GoofishSKU, quantity, index int) string {
	name := sku.KeyName
	if name == "" {
		prefix := s.cfg.Goofish.KeyNamePrefix
		if prefix == "" {
			prefix = "闲鱼"
		}
		name = prefix + "-" + sku.Name
	}
	if quantity > 1 {
		name = fmt.Sprintf("%s-%d", name, index+1)
	}
	return name
}

func (s *GoofishService) generateOutOrderNo() string {
	s.orderSeqMu.Lock()
	s.orderSeq++
	seq := s.orderSeq
	s.orderSeqMu.Unlock()
	return fmt.Sprintf("GF%s%06d", time.Now().Format("20060102150405"), seq)
}
