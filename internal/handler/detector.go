package handler

import (
	"net/http"
	"strconv"

	"github.com/frp-admin/frp-admin/internal/logger"
	"github.com/frp-admin/frp-admin/internal/model"
	"github.com/frp-admin/frp-admin/internal/service"
	"github.com/gin-gonic/gin"
)

// DetectorHandler 检测处理器
type DetectorHandler struct {
	detectorService service.DetectorService
}

// NewDetectorHandler 创建检测处理器
func NewDetectorHandler(detectorService service.DetectorService) *DetectorHandler {
	return &DetectorHandler{
		detectorService: detectorService,
	}
}

// RegisterDetectorRoutes 注册检测路由
func (h *DetectorHandler) RegisterDetectorRoutes(r *gin.RouterGroup) {
	detector := r.Group("/detect")
	{
		detector.GET("/port", h.CheckPort)
		detector.GET("/server", h.CheckServer)
		detector.POST("/proxy", h.CheckProxy)
		detector.GET("/network", h.GetNetworkInfo)
	}
}

// CheckPort 检查端口
func (h *DetectorHandler) CheckPort(c *gin.Context) {
	portStr := c.Query("port")
	if portStr == "" {
		c.JSON(http.StatusBadRequest, model.Response{
			Code:    400,
			Message: "缺少端口参数",
		})
		return
	}

	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 || port > 65535 {
		c.JSON(http.StatusBadRequest, model.Response{
			Code:    400,
			Message: "端口参数无效",
		})
		return
	}

	result := h.detectorService.CheckLocalPort(c.Request.Context(), port)
	c.JSON(http.StatusOK, model.Response{
		Code:    0,
		Message: "success",
		Data:    result,
	})
}

// CheckServer 检查服务器可达性
func (h *DetectorHandler) CheckServer(c *gin.Context) {
	host := c.Query("host")
	portStr := c.Query("port")

	if host == "" || portStr == "" {
		c.JSON(http.StatusBadRequest, model.Response{
			Code:    400,
			Message: "缺少主机或端口参数",
		})
		return
	}

	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 || port > 65535 {
		c.JSON(http.StatusBadRequest, model.Response{
			Code:    400,
			Message: "端口参数无效",
		})
		return
	}

	if err := h.detectorService.CheckServerReachable(c.Request.Context(), host, port); err != nil {
		logger.Warnf("服务器检测失败: %v", err)
		c.JSON(http.StatusOK, model.Response{
			Code:    0,
			Message: "success",
			Data: gin.H{
				"reachable": false,
				"error":     err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, model.Response{
		Code:    0,
		Message: "success",
		Data: gin.H{
			"reachable": true,
		},
	})
}

// CheckProxy 检查代理配置
func (h *DetectorHandler) CheckProxy(c *gin.Context) {
	var req struct {
		LocalIP   string `json:"localIP" binding:"required"`
		LocalPort int    `json:"localPort" binding:"required,min=1,max=65535"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Code:    400,
			Message: "请求参数错误",
			Data:    err.Error(),
		})
		return
	}

	result := h.detectorService.CheckProxyConfig(c.Request.Context(), req.LocalIP, req.LocalPort)
	c.JSON(http.StatusOK, model.Response{
		Code:    0,
		Message: "success",
		Data:    result,
	})
}

// GetNetworkInfo 获取网络信息
func (h *DetectorHandler) GetNetworkInfo(c *gin.Context) {
	info := h.detectorService.GetNetworkInfo(c.Request.Context())
	c.JSON(http.StatusOK, model.Response{
		Code:    0,
		Message: "success",
		Data:    info,
	})
}
