package model

import (
	"time"
)

// Response 通用响应
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ListResponse 列表响应
type ListResponse struct {
	Total int64       `json:"total"`
	List  interface{} `json:"list"`
}

// PageRequest 分页请求
type PageRequest struct {
	Page     int    `form:"page" json:"page" binding:"min=1"`
	PageSize int    `form:"pageSize" json:"pageSize" binding:"min=1,max=100"`
	Keyword  string `form:"keyword" json:"keyword"`
}

// GetOffset 获取偏移量
func (p *PageRequest) GetOffset() int {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = 10
	}
	return (p.Page - 1) * p.PageSize
}

// GetLimit 获取限制数
func (p *PageRequest) GetLimit() int {
	if p.PageSize < 1 {
		p.PageSize = 10
	}
	if p.PageSize > 100 {
		p.PageSize = 100
	}
	return p.PageSize
}

// StartFRPCRequest 启动请求
type StartFRPCRequest struct {
	ConfigID string `json:"configId,omitempty"`
}

// StopFRPCRequest 停止请求
type StopFRPCRequest struct {
	Force bool `json:"force,omitempty"`
}

// SaveConfigRequest 保存配置请求
type SaveConfigRequest struct {
	Content string `json:"content" binding:"required"`
}

// UpdateProxyRequest 更新代理请求
type UpdateProxyRequest struct {
	Name            string   `json:"name" binding:"required"`
	Type            ProxyType `json:"type" binding:"required"`
	LocalIP         string   `json:"localIP" binding:"required,ip"`
	LocalPort       int      `json:"localPort" binding:"required,min=1,max=65535"`
	RemotePort      int      `json:"remotePort,omitempty" binding:"omitempty,min=1,max=65535"`
	CustomDomains   []string `json:"customDomains,omitempty"`
	SubDomain       string   `json:"subDomain,omitempty"`
	Locations       []string `json:"locations,omitempty"`
	HTTPUser        string   `json:"httpUser,omitempty"`
	HTTPPassword    string   `json:"httpPassword,omitempty"`
	UseEncryption   bool     `json:"useEncryption,omitempty"`
	UseCompression  bool     `json:"useCompression,omitempty"`
	Enabled         bool     `json:"enabled,omitempty"`
}

// FRPCStatusResponse 状态响应
type FRPCStatusResponse struct {
	Status      FRPCStatus `json:"status"`
	PID         int        `json:"pid,omitempty"`
	StartTime   *time.Time `json:"startTime,omitempty"`
	Uptime      string     `json:"uptime,omitempty"`
	Version     string     `json:"version,omitempty"`
	ProxyCount  int        `json:"proxyCount"`
}

// LogQueryRequest 日志查询请求
type LogQueryRequest struct {
	PageRequest
	Level     string    `form:"level" json:"level"`
	StartTime time.Time `form:"startTime" json:"startTime" time_format:"2006-01-02 15:04:05"`
	EndTime   time.Time `form:"endTime" json:"endTime" time_format:"2006-01-02 15:04:05"`
}

// WebSocketMessage WebSocket消息
type WebSocketMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
}
