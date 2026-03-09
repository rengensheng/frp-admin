package middleware

import (
	"fmt"
	"net/http"

	"github.com/frp-admin/frp-admin/internal/logger"
	"github.com/frp-admin/frp-admin/internal/model"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Recovery 错误恢复中间件
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error("Panic recovered",
					zap.Any("error", err),
					zap.String("path", c.Request.URL.Path),
					zap.String("method", c.Request.Method),
				)

				c.JSON(http.StatusInternalServerError, model.Response{
					Code:    500,
					Message: "Internal Server Error",
					Data:    fmt.Sprintf("%v", err),
				})
				c.Abort()
			}
		}()
		c.Next()
	}
}
