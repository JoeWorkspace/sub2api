package middleware

import (
	"bytes"
	"crypto/md5"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
)

const (
	// goofishTimestampTolerance 签名时间戳容差 (5分钟)
	goofishTimestampTolerance = 5 * 60
)

// goofishErrorResponse 闲管家标准错误响应
type goofishErrorResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

// GoofishSignAuth 闲管家签名验证中间件
func GoofishSignAuth(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		mchID := c.Query("mch_id")
		timestamp := c.Query("timestamp")
		sign := c.Query("sign")

		// 参数完整性检查
		if mchID == "" || timestamp == "" || sign == "" {
			slog.Warn("闲管家签名验证失败: 缺少参数",
				"mch_id", mchID,
				"has_timestamp", timestamp != "",
				"has_sign", sign != "",
			)
			c.JSON(http.StatusOK, goofishErrorResponse{
				Code: 1001,
				Msg:  "签名验证失败: 缺少必要参数",
			})
			c.Abort()
			return
		}

		// 验证商户ID
		if mchID != cfg.Goofish.MchID {
			slog.Warn("闲管家签名验证失败: 商户ID不匹配",
				"received_mch_id", mchID,
				"expected_mch_id", cfg.Goofish.MchID,
			)
			c.JSON(http.StatusOK, goofishErrorResponse{
				Code: 1001,
				Msg:  "签名验证失败: 商户ID不匹配",
			})
			c.Abort()
			return
		}

		// 验证时间戳 (5分钟有效)
		var ts int64
		if _, err := fmt.Sscanf(timestamp, "%d", &ts); err != nil {
			c.JSON(http.StatusOK, goofishErrorResponse{
				Code: 1001,
				Msg:  "签名验证失败: 时间戳格式错误",
			})
			c.Abort()
			return
		}

		now := time.Now().Unix()
		if math.Abs(float64(now-ts)) > goofishTimestampTolerance {
			slog.Warn("闲管家签名验证失败: 时间戳过期",
				"timestamp", ts,
				"now", now,
				"diff", now-ts,
			)
			c.JSON(http.StatusOK, goofishErrorResponse{
				Code: 1001,
				Msg:  "签名验证失败: 时间戳过期",
			})
			c.Abort()
			return
		}

		// 读取并缓存请求体
		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusOK, goofishErrorResponse{
				Code: 1001,
				Msg:  "签名验证失败: 读取请求体错误",
			})
			c.Abort()
			return
		}
		// 回写请求体供后续handler使用
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		// 计算签名: md5(appID + "," + appSecret + "," + bodyMd5 + "," + timestamp + "," + mchID + "," + mchSecret)
		bodyMd5 := fmt.Sprintf("%x", md5.Sum(bodyBytes))
		raw := cfg.Goofish.AppID + "," + cfg.Goofish.AppSecret + "," + bodyMd5 + "," + timestamp + "," + mchID + "," + cfg.Goofish.MchSecret
		expectedSign := fmt.Sprintf("%x", md5.Sum([]byte(raw)))

		if sign != expectedSign {
			slog.Warn("闲管家签名验证失败: 签名不匹配",
				"received_sign", sign,
				"expected_sign", expectedSign,
			)
			c.JSON(http.StatusOK, goofishErrorResponse{
				Code: 1001,
				Msg:  "签名验证失败",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
