package handler

import (
	"net/http"

	"github.com/frp-admin/frp-admin/internal/logger"
	"github.com/frp-admin/frp-admin/internal/model"
	"github.com/frp-admin/frp-admin/internal/service"
	"github.com/gin-gonic/gin"
)

// Handler HTTP处理器
type Handler struct {
	frpcService service.FRPCService
}

// NewHandler 创建处理器
func NewHandler(frpcService service.FRPCService) *Handler {
	return &Handler{
		frpcService: frpcService,
	}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")
	{
		// 状态相关
		api.GET("/status", h.GetStatus)

		// 控制相关
		api.POST("/control/start", h.StartFRPC)
		api.POST("/control/stop", h.StopFRPC)
		api.POST("/control/restart", h.RestartFRPC)

		// 配置相关
		api.GET("/config", h.GetConfig)
		api.POST("/config", h.SaveConfig)

		// 日志相关
		api.GET("/logs", h.GetLogs)
	}

	// WebSocket
	r.GET("/ws/logs", h.WebSocketLogs)
}

// GetStatus 获取FRPC状态
func (h *Handler) GetStatus(c *gin.Context) {
	status, err := h.frpcService.GetStatus(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Response{
			Code:    500,
			Message: "获取状态失败",
			Data:    err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.Response{
		Code:    0,
		Message: "success",
		Data:    status,
	})
}

// StartFRPC 启动FRPC
func (h *Handler) StartFRPC(c *gin.Context) {
	var req model.StartFRPCRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// 允许空请求体
		if c.Request.ContentLength > 0 {
			c.JSON(http.StatusBadRequest, model.Response{
				Code:    400,
				Message: "请求参数错误",
				Data:    err.Error(),
			})
			return
		}
	}

	if err := h.frpcService.Start(c.Request.Context()); err != nil {
		logger.Warnf("启动FRPC失败: %v", err)
		c.JSON(http.StatusBadRequest, model.Response{
			Code:    400,
			Message: "启动失败",
			Data:    err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.Response{
		Code:    0,
		Message: "FRPC 启动成功",
	})
}

// StopFRPC 停止FRPC
func (h *Handler) StopFRPC(c *gin.Context) {
	var req model.StopFRPCRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if c.Request.ContentLength > 0 {
			c.JSON(http.StatusBadRequest, model.Response{
				Code:    400,
				Message: "请求参数错误",
				Data:    err.Error(),
			})
			return
		}
	}

	if err := h.frpcService.Stop(c.Request.Context(), req.Force); err != nil {
		logger.Warnf("停止FRPC失败: %v", err)
		c.JSON(http.StatusBadRequest, model.Response{
			Code:    400,
			Message: "停止失败",
			Data:    err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.Response{
		Code:    0,
		Message: "FRPC 停止成功",
	})
}

// RestartFRPC 重启FRPC
func (h *Handler) RestartFRPC(c *gin.Context) {
	if err := h.frpcService.Restart(c.Request.Context()); err != nil {
		logger.Warnf("重启FRPC失败: %v", err)
		c.JSON(http.StatusInternalServerError, model.Response{
			Code:    500,
			Message: "重启失败",
			Data:    err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.Response{
		Code:    0,
		Message: "FRPC 重启成功",
	})
}

// GetConfig 获取配置
func (h *Handler) GetConfig(c *gin.Context) {
	config, err := h.frpcService.GetConfig(c.Request.Context())
	if err != nil {
		logger.Warnf("获取配置失败: %v", err)
		c.JSON(http.StatusInternalServerError, model.Response{
			Code:    500,
			Message: "获取配置失败",
			Data:    err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.Response{
		Code:    0,
		Message: "success",
		Data: gin.H{
			"content": config,
		},
	})
}

// SaveConfig 保存配置
func (h *Handler) SaveConfig(c *gin.Context) {
	var req model.SaveConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Code:    400,
			Message: "请求参数错误",
			Data:    err.Error(),
		})
		return
	}

	if err := h.frpcService.SaveConfig(c.Request.Context(), req.Content); err != nil {
		logger.Warnf("保存配置失败: %v", err)
		c.JSON(http.StatusInternalServerError, model.Response{
			Code:    500,
			Message: "保存配置失败",
			Data:    err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.Response{
		Code:    0,
		Message: "配置保存成功",
	})
}

// GetLogs 获取日志
func (h *Handler) GetLogs(c *gin.Context) {
	var req model.LogQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Code:    400,
			Message: "请求参数错误",
			Data:    err.Error(),
		})
		return
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 50
	}

	logs, total, err := h.frpcService.GetLogs(c.Request.Context(), req.Page, req.PageSize)
	if err != nil {
		logger.Warnf("获取日志失败: %v", err)
		c.JSON(http.StatusInternalServerError, model.Response{
			Code:    500,
			Message: "获取日志失败",
			Data:    err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.Response{
		Code:    0,
		Message: "success",
		Data: model.ListResponse{
			Total: total,
			List:  logs,
		},
	})
}
