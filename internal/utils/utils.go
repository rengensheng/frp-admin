package utils

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// GenerateID 生成唯一ID
func GenerateID() string {
	return uuid.New().String()[:8]
}

// ToTOMLStringArray 将字符串数组转换为TOML格式
func ToTOMLStringArray(arr []string) string {
	if len(arr) == 0 {
		return "[]"
	}
	quoted := make([]string, len(arr))
	for i, s := range arr {
		quoted[i] = fmt.Sprintf(`"%s"`, s)
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

// ParseTOMLStringArray 解析TOML字符串数组
func ParseTOMLStringArray(s string) []string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")
	if s == "" {
		return []string{}
	}

	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		p = strings.Trim(p, `"`)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

// CheckPortAvailable 检查端口是否可用
func CheckPortAvailable(host string, port int) error {
	addr := fmt.Sprintf("%s:%d", host, port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("端口 %d 已被占用或无法访问", port)
	}
	listener.Close()
	return nil
}

// CheckLocalPort 检查本地端口是否正在监听
func CheckLocalPort(port int) bool {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// CheckHostReachable 检查主机是否可达
func CheckHostReachable(host string, port int, timeout time.Duration) error {
	addr := fmt.Sprintf("%s:%d", host, port)
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return fmt.Errorf("无法连接到 %s: %v", addr, err)
	}
	conn.Close()
	return nil
}

// GetLocalIPs 获取本机IP地址列表
func GetLocalIPs() ([]string, error) {
	var ips []string
	
	// 添加本地地址
	ips = append(ips, "127.0.0.1")

	ifaces, err := net.Interfaces()
	if err != nil {
		return ips, err
	}

	for _, iface := range ifaces {
		// 跳过回环和禁用接口
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}

			if ip != nil && ip.To4() != nil {
				ips = append(ips, ip.String())
			}
		}
	}

	return ips, nil
}

// ParsePortRange 解析端口范围
func ParsePortRange(s string) (int, int, error) {
	// 单个端口
	if port, err := strconv.Atoi(s); err == nil {
		return port, port, nil
	}

	// 端口范围
	parts := strings.Split(s, "-")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("无效的端口范围: %s", s)
	}

	start, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, 0, err
	}

	end, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, 0, err
	}

	if start > end {
		return 0, 0, fmt.Errorf("端口范围无效: %d > %d", start, end)
	}

	return start, end, nil
}

// FormatDuration 格式化持续时间
func FormatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

// ValidateProxyName 验证代理名称
func ValidateProxyName(name string) error {
	if name == "" {
		return fmt.Errorf("代理名称不能为空")
	}
	if len(name) > 50 {
		return fmt.Errorf("代理名称过长")
	}
	// 只允许字母、数字、下划线和连字符
	for _, c := range name {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || 
			 (c >= '0' && c <= '9') || c == '_' || c == '-') {
			return fmt.Errorf("代理名称只能包含字母、数字、下划线和连字符")
		}
	}
	return nil
}

// ValidateDomain 验证域名
func ValidateDomain(domain string) error {
	if domain == "" {
		return nil
	}
	if strings.Contains(domain, " ") {
		return fmt.Errorf("域名不能包含空格")
	}
	if strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return fmt.Errorf("域名不能以点开头或结尾")
	}
	return nil
}
