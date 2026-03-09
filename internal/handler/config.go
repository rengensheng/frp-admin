package handler

import (
	"net/http"

	"github.com/frp-admin/frp-admin/internal/logger"
	"github.com/frp-admin/frp-admin/internal/model"
	"github.com/frp-admin/frp-admin/internal/service"
	"github.com/gin-gonic/gin"
)

// ConfigHandler 配置处理器
type ConfigHandler struct {
	configService   service.ConfigService
}

// NewConfigHandler 创建配置处理器
func NewConfigHandler(configService service.ConfigService) *ConfigHandler {
	return &ConfigHandler{
		configService: configService,
	}
}

// RegisterConfigRoutes 注册配置路由
func (h *ConfigHandler) RegisterConfigRoutes(r *gin.RouterGroup) {
	config := r.Group("/config")
	{
		config.GET("/structured", h.GetStructuredConfig)
		config.POST("/structured", h.SaveStructuredConfig)
		config.GET("/raw", h.GetRawConfig)
		config.POST("/raw", h.SaveRawConfig)
	}
}

// GetStructuredConfig 获取结构化配置
func (h *ConfigHandler) GetStructuredConfig(c *gin.Context) {
	cfg, err := h.configService.GetStructured(c.Request.Context())
	if err != nil {
		logger.Warnf("获取结构化配置失败: %v", err)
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
		Data:    cfg,
	})
}

// SaveStructuredConfig 保存结构化配置
func (h *ConfigHandler) SaveStructuredConfig(c *gin.Context) {
	var cfg model.StructuredConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Code:    400,
			Message: "请求参数错误",
			Data:    err.Error(),
		})
		return
	}

	if err := h.configService.SaveStructured(c.Request.Context(), &cfg); err != nil {
		logger.Warnf("保存结构化配置失败: %v", err)
		c.JSON(http.StatusBadRequest, model.Response{
			Code:    400,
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

// GetRawConfig 获取原始配置
func (h *ConfigHandler) GetRawConfig(c *gin.Context) {
	content, err := h.configService.GetRaw(c.Request.Context())
	if err != nil {
		logger.Warnf("获取原始配置失败: %v", err)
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
			"content": content,
		},
	})
}

// SaveRawConfig 保存原始配置
func (h *ConfigHandler) SaveRawConfig(c *gin.Context) {
	var req struct {
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Code:    400,
			Message: "请求参数错误",
			Data:    err.Error(),
		})
		return
	}

	if err := h.configService.SaveRaw(c.Request.Context(), req.Content); err != nil {
		logger.Warnf("保存原始配置失败: %v", err)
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
