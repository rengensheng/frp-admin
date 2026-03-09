package model

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/frp-admin/frp-admin/internal/utils"
)

// StructuredConfig 结构化配置
type StructuredConfig struct {
	Server    ServerSettings    `json:"server"`
	Auth      AuthSettings      `json:"auth"`
	Transport TransportSettings `json:"transport"`
	Log       LogSettings       `json:"log"`
	WebServer WebServerSettings `json:"webServer"`
	Proxies   []ProxySettings   `json:"proxies"`
}

// ServerSettings 服务器设置
type ServerSettings struct {
	Addr string `json:"addr"`
	Port int    `json:"port"`
	User string `json:"user,omitempty"`
}

// AuthSettings 认证设置
type AuthSettings struct {
	Method string `json:"method"`
	Token  string `json:"token,omitempty"`
	User   string `json:"user,omitempty"`
}

// TransportSettings 传输设置
type TransportSettings struct {
	PoolCount               int  `json:"poolCount"`
	TCPMux                  bool `json:"tcpMux"`
	TCPMuxKeepaliveInterval int  `json:"tcpMuxKeepaliveInterval"`
	HeartbeatInterval       int  `json:"heartbeatInterval"`
	HeartbeatTimeout        int  `json:"heartbeatTimeout"`
	TLSEnable               bool `json:"tlsEnable"`
}

// LogSettings 日志设置
type LogSettings struct {
	To      string `json:"to"`
	Level   string `json:"level"`
	MaxDays int    `json:"maxDays"`
}

// WebServerSettings Web服务器设置
type WebServerSettings struct {
	Addr     string `json:"addr,omitempty"`
	Port     int    `json:"port,omitempty"`
	User     string `json:"user,omitempty"`
	Password string `json:"password,omitempty"`
	Enable   bool   `json:"enable"`
}

// ProxySettings 代理设置
type ProxySettings struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Type          string   `json:"type"`
	LocalIP       string   `json:"localIP"`
	LocalPort     int      `json:"localPort"`
	RemotePort    int      `json:"remotePort,omitempty"`
	CustomDomains []string `json:"customDomains,omitempty"`
	SubDomain     string   `json:"subDomain,omitempty"`
	Locations     []string `json:"locations,omitempty"`
	HTTPUser      string   `json:"httpUser,omitempty"`
	HTTPPassword  string   `json:"httpPassword,omitempty"`
	UseEncryption bool     `json:"useEncryption"`
	UseCompression bool    `json:"useCompression"`
}

// ToTOML 转换为TOML格式
func (c *StructuredConfig) ToTOML() string {
	var b strings.Builder

	// Server section
	b.WriteString("# 服务器配置\n")
	b.WriteString(fmt.Sprintf("serverAddr = \"%s\"\n", c.Server.Addr))
	b.WriteString(fmt.Sprintf("serverPort = %d\n", c.Server.Port))
	if c.Server.User != "" {
		b.WriteString(fmt.Sprintf("user = \"%s\"\n", c.Server.User))
	}
	b.WriteString("\n")

	// Auth section
	b.WriteString("# 身份验证\n")
	b.WriteString(fmt.Sprintf("auth.method = \"%s\"\n", c.Auth.Method))
	if c.Auth.Token != "" {
		b.WriteString(fmt.Sprintf("auth.token = \"%s\"\n", c.Auth.Token))
	}
	b.WriteString("\n")

	// Transport section
	b.WriteString("# 传输配置\n")
	b.WriteString(fmt.Sprintf("transport.poolCount = %d\n", c.Transport.PoolCount))
	b.WriteString(fmt.Sprintf("transport.tcpMux = %t\n", c.Transport.TCPMux))
	b.WriteString(fmt.Sprintf("transport.tcpMuxKeepaliveInterval = %d\n", c.Transport.TCPMuxKeepaliveInterval))
	b.WriteString(fmt.Sprintf("transport.heartbeatInterval = %d\n", c.Transport.HeartbeatInterval))
	b.WriteString(fmt.Sprintf("transport.heartbeatTimeout = %d\n", c.Transport.HeartbeatTimeout))
	b.WriteString(fmt.Sprintf("transport.tls.enable = %t\n", c.Transport.TLSEnable))
	b.WriteString("\n")

	// Log section
	b.WriteString("# 日志配置\n")
	b.WriteString(fmt.Sprintf("log.to = \"%s\"\n", c.Log.To))
	b.WriteString(fmt.Sprintf("log.level = \"%s\"\n", c.Log.Level))
	b.WriteString(fmt.Sprintf("log.maxDays = %d\n", c.Log.MaxDays))
	b.WriteString("\n")

	// WebServer section
	if c.WebServer.Enable {
		b.WriteString("# Web 管理界面\n")
		if c.WebServer.Addr != "" {
			b.WriteString(fmt.Sprintf("webServer.addr = \"%s\"\n", c.WebServer.Addr))
		}
		if c.WebServer.Port > 0 {
			b.WriteString(fmt.Sprintf("webServer.port = %d\n", c.WebServer.Port))
		}
		if c.WebServer.User != "" {
			b.WriteString(fmt.Sprintf("webServer.user = \"%s\"\n", c.WebServer.User))
		}
		if c.WebServer.Password != "" {
			b.WriteString(fmt.Sprintf("webServer.password = \"%s\"\n", c.WebServer.Password))
		}
		b.WriteString("\n")
	}

	// Proxies section
	if len(c.Proxies) > 0 {
		b.WriteString("# ==================== 代理配置 ====================\n\n")
		for _, proxy := range c.Proxies {
			b.WriteString(proxy.toTOML())
			b.WriteString("\n")
		}
	}

	return b.String()
}

// toTOML 代理转换为TOML
func (p *ProxySettings) toTOML() string {
	var b strings.Builder

	b.WriteString(fmt.Sprintf("[[proxies]]\n"))
	b.WriteString(fmt.Sprintf("name = \"%s\"\n", p.Name))
	b.WriteString(fmt.Sprintf("type = \"%s\"\n", p.Type))
	b.WriteString(fmt.Sprintf("localIP = \"%s\"\n", p.LocalIP))
	b.WriteString(fmt.Sprintf("localPort = %d\n", p.LocalPort))

	// Type-specific fields
	switch p.Type {
	case "tcp", "udp":
		if p.RemotePort > 0 {
			b.WriteString(fmt.Sprintf("remotePort = %d\n", p.RemotePort))
		}
	case "http", "https":
		if len(p.CustomDomains) > 0 {
			b.WriteString(fmt.Sprintf("customDomains = %s\n", utils.ToTOMLStringArray(p.CustomDomains)))
		}
		if p.SubDomain != "" {
			b.WriteString(fmt.Sprintf("subdomain = \"%s\"\n", p.SubDomain))
		}
		if len(p.Locations) > 0 {
			b.WriteString(fmt.Sprintf("locations = %s\n", utils.ToTOMLStringArray(p.Locations)))
		}
		if p.HTTPUser != "" {
			b.WriteString(fmt.Sprintf("httpUser = \"%s\"\n", p.HTTPUser))
		}
		if p.HTTPPassword != "" {
			b.WriteString(fmt.Sprintf("httpPassword = \"%s\"\n", p.HTTPPassword))
		}
	}

	// Common options
	if p.UseEncryption {
		b.WriteString("transport.useEncryption = true\n")
	}
	if p.UseCompression {
		b.WriteString("transport.useCompression = true\n")
	}

	return b.String()
}

// ParseStructuredConfig 从TOML解析结构化配置
func ParseStructuredConfig(toml string) (*StructuredConfig, error) {
	cfg := &StructuredConfig{
		Server: ServerSettings{
			Addr: "127.0.0.1",
			Port: 7000,
		},
		Auth: AuthSettings{
			Method: "token",
		},
		Transport: TransportSettings{
			PoolCount:               5,
			TCPMux:                  true,
			TCPMuxKeepaliveInterval: 30,
			HeartbeatInterval:       30,
			HeartbeatTimeout:        90,
			TLSEnable:               false,
		},
		Log: LogSettings{
			To:      "console",
			Level:   "info",
			MaxDays: 3,
		},
		Proxies: []ProxySettings{},
	}

	lines := strings.Split(toml, "\n")
	var currentProxy *ProxySettings

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse proxy section
		if line == "[[proxies]]" {
			if currentProxy != nil {
				cfg.Proxies = append(cfg.Proxies, *currentProxy)
			}
			currentProxy = &ProxySettings{
				ID:      utils.GenerateID(),
				LocalIP: "127.0.0.1",
			}
			continue
		}

		// Parse key=value
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Remove quotes
		value = strings.Trim(value, `"`)

		// Parse global settings
		if currentProxy == nil {
			switch key {
			case "serverAddr":
				cfg.Server.Addr = value
			case "serverPort":
				cfg.Server.Port, _ = strconv.Atoi(value)
			case "user":
				cfg.Server.User = value
			case "auth.method":
				cfg.Auth.Method = value
			case "auth.token":
				cfg.Auth.Token = value
			case "transport.poolCount":
				cfg.Transport.PoolCount, _ = strconv.Atoi(value)
			case "transport.tcpMux":
				cfg.Transport.TCPMux, _ = strconv.ParseBool(value)
			case "transport.tcpMuxKeepaliveInterval":
				cfg.Transport.TCPMuxKeepaliveInterval, _ = strconv.Atoi(value)
			case "transport.heartbeatInterval":
				cfg.Transport.HeartbeatInterval, _ = strconv.Atoi(value)
			case "transport.heartbeatTimeout":
				cfg.Transport.HeartbeatTimeout, _ = strconv.Atoi(value)
			case "transport.tls.enable":
				cfg.Transport.TLSEnable, _ = strconv.ParseBool(value)
			case "log.to":
				cfg.Log.To = value
			case "log.level":
				cfg.Log.Level = value
			case "log.maxDays":
				cfg.Log.MaxDays, _ = strconv.Atoi(value)
			case "webServer.addr":
				cfg.WebServer.Addr = value
				cfg.WebServer.Enable = true
			case "webServer.port":
				cfg.WebServer.Port, _ = strconv.Atoi(value)
				cfg.WebServer.Enable = true
			case "webServer.user":
				cfg.WebServer.User = value
				cfg.WebServer.Enable = true
			case "webServer.password":
				cfg.WebServer.Password = value
				cfg.WebServer.Enable = true
			}
		} else {
			// Parse proxy settings
			switch key {
			case "name":
				currentProxy.Name = value
			case "type":
				currentProxy.Type = value
			case "localIP":
				currentProxy.LocalIP = value
			case "localPort":
				currentProxy.LocalPort, _ = strconv.Atoi(value)
			case "remotePort":
				currentProxy.RemotePort, _ = strconv.Atoi(value)
			case "customDomains":
				currentProxy.CustomDomains = utils.ParseTOMLStringArray(value)
			case "subdomain":
				currentProxy.SubDomain = value
			case "locations":
				currentProxy.Locations = utils.ParseTOMLStringArray(value)
			case "httpUser":
				currentProxy.HTTPUser = value
			case "httpPassword":
				currentProxy.HTTPPassword = value
			case "transport.useEncryption":
				currentProxy.UseEncryption, _ = strconv.ParseBool(value)
			case "transport.useCompression":
				currentProxy.UseCompression, _ = strconv.ParseBool(value)
			}
		}
	}

	// Append last proxy
	if currentProxy != nil {
		cfg.Proxies = append(cfg.Proxies, *currentProxy)
	}

	return cfg, nil
}

// DefaultStructuredConfig 获取默认结构化配置
func DefaultStructuredConfig() *StructuredConfig {
	return &StructuredConfig{
		Server: ServerSettings{
			Addr: "127.0.0.1",
			Port: 7000,
		},
		Auth: AuthSettings{
			Method: "token",
			Token:  "your_token_here",
		},
		Transport: TransportSettings{
			PoolCount:               5,
			TCPMux:                  true,
			TCPMuxKeepaliveInterval: 30,
			HeartbeatInterval:       30,
			HeartbeatTimeout:        90,
			TLSEnable:               false,
		},
		Log: LogSettings{
			To:      "console",
			Level:   "info",
			MaxDays: 3,
		},
		WebServer: WebServerSettings{
			Enable: false,
		},
		Proxies: []ProxySettings{
			{
				ID:         utils.GenerateID(),
				Name:       "ssh",
				Type:       "tcp",
				LocalIP:    "127.0.0.1",
				LocalPort:  22,
				RemotePort: 6000,
			},
		},
	}
}
