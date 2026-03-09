package service

import (
	"context"
	"fmt"
	"time"

	"github.com/frp-admin/frp-admin/internal/utils"
)

// DetectorService 检测服务接口
type DetectorService interface {
	CheckLocalPort(ctx context.Context, port int) PortCheckResult
	CheckServerReachable(ctx context.Context, host string, port int) error
	CheckProxyConfig(ctx context.Context, localIP string, localPort int) ProxyCheckResult
	GetNetworkInfo(ctx context.Context) NetworkInfo
}

// PortCheckResult 端口检测结果
type PortCheckResult struct {
	Port      int    `json:"port"`
	Available bool   `json:"available"`
	Listening bool   `json:"listening"`
	Message   string `json:"message"`
}

// ProxyCheckResult 代理配置检测结果
type ProxyCheckResult struct {
	LocalIP       string          `json:"localIP"`
	LocalPort     int             `json:"localPort"`
	PortAvailable bool            `json:"portAvailable"`
	Listening     bool            `json:"listening"`
	Issues        []string        `json:"issues"`
	Suggestions   []string        `json:"suggestions"`
}

// NetworkInfo 网络信息
type NetworkInfo struct {
	LocalIPs      []string `json:"localIPs"`
	Hostname      string   `json:"hostname"`
	RecommendIP   string   `json:"recommendIP"`
}

// detectorService 检测服务实现
type detectorService struct{}

// NewDetectorService 创建检测服务
func NewDetectorService() DetectorService {
	return &detectorService{}
}

func (s *detectorService) CheckLocalPort(ctx context.Context, port int) PortCheckResult {
	result := PortCheckResult{
		Port:    port,
		Message: "检测完成",
	}

	// 检查端口是否被占用
	if err := utils.CheckPortAvailable("127.0.0.1", port); err != nil {
		result.Available = false
		// 检查是否有服务在监听
		if utils.CheckLocalPort(port) {
			result.Listening = true
			result.Message = fmt.Sprintf("端口 %d 已被占用，有服务正在监听", port)
		} else {
			result.Message = fmt.Sprintf("端口 %d 无法使用: %v", port, err)
		}
	} else {
		result.Available = true
		result.Message = fmt.Sprintf("端口 %d 可用", port)
	}

	return result
}

func (s *detectorService) CheckServerReachable(ctx context.Context, host string, port int) error {
	return utils.CheckHostReachable(host, port, 5*time.Second)
}

func (s *detectorService) CheckProxyConfig(ctx context.Context, localIP string, localPort int) ProxyCheckResult {
	result := ProxyCheckResult{
		LocalIP:   localIP,
		LocalPort: localPort,
		Issues:    []string{},
		Suggestions: []string{},
	}

	// 检查本地端口
	portCheck := s.CheckLocalPort(ctx, localPort)
	result.PortAvailable = portCheck.Available
	result.Listening = portCheck.Listening

	if !portCheck.Available && !portCheck.Listening {
		result.Issues = append(result.Issues, fmt.Sprintf("端口 %d 无法使用", localPort))
	}

	// 检查IP地址
	if localIP == "" || localIP == "127.0.0.1" || localIP == "localhost" {
		result.Suggestions = append(result.Suggestions, "使用 127.0.0.1 只能本地访问，如需外部访问请使用 0.0.0.0 或本机IP")
	}

	// 检查是否有服务监听
	if !portCheck.Listening {
		result.Issues = append(result.Issues, fmt.Sprintf("端口 %d 没有检测到服务监听，请确保服务已启动", localPort))
		result.Suggestions = append(result.Suggestions, fmt.Sprintf("请确保本地服务已在 %s:%d 启动", localIP, localPort))
	}

	return result
}

func (s *detectorService) GetNetworkInfo(ctx context.Context) NetworkInfo {
	info := NetworkInfo{}

	// 获取本机IP列表
	ips, _ := utils.GetLocalIPs()
	info.LocalIPs = ips

	// 获取主机名
	hostname, _ := utils.GetHostname()
	info.Hostname = hostname

	// 推荐IP
	if len(ips) > 1 {
		// 优先推荐非127.0.0.1的地址
		for _, ip := range ips {
			if ip != "127.0.0.1" {
				info.RecommendIP = ip
				break
			}
		}
	}
	if info.RecommendIP == "" && len(ips) > 0 {
		info.RecommendIP = ips[0]
	}

	return info
}
