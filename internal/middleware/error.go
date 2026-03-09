package middleware

import (
	"net/http"

	"github.com/frp-admin/frp-admin/internal/model"
	"github.com/gin-gonic/gin"
)

// ErrorHandler 统一错误处理中间件
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			
			// 检查是否已经有响应
			if c.Writer.Written() {
				return
			}

			c.JSON(http.StatusBadRequest, model.Response{
				Code:    400,
				Message: "Bad Request",
				Data:    err.Error(),
			})
		}
	}
}
