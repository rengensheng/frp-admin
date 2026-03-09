package model

import (
	"time"

	"github.com/google/uuid"
)

// ProxyType 代理类型
type ProxyType string

const (
	ProxyTypeTCP     ProxyType = "tcp"
	ProxyTypeUDP     ProxyType = "udp"
	ProxyTypeHTTP    ProxyType = "http"
	ProxyTypeHTTPS   ProxyType = "https"
	ProxyTypeSTCP    ProxyType = "stcp"
	ProxyTypeSUDP    ProxyType = "sudp"
	ProxyTypeXTCP    ProxyType = "xtcp"
	ProxyTypeTCPMUX  ProxyType = "tcpmux"
)

// FRPCStatus 客户端状态
type FRPCStatus string

const (
	FRPCStatusStopped  FRPCStatus = "stopped"
	FRPCStatusStarting FRPCStatus = "starting"
	FRPCStatusRunning  FRPCStatus = "running"
	FRPCStatusStopping FRPCStatus = "stopping"
	FRPCStatusError    FRPCStatus = "error"
)

// Proxy 代理配置
type Proxy struct {
	ID            string     `json:"id" gorm:"primaryKey"`
	Name          string     `json:"name" gorm:"uniqueIndex;not null"`
	Type          ProxyType  `json:"type" gorm:"not null"`
	LocalIP       string     `json:"localIP" gorm:"not null"`
	LocalPort     int        `json:"localPort" gorm:"not null"`
	RemotePort    int        `json:"remotePort"`
	CustomDomains []string   `json:"customDomains" gorm:"serializer:json"`
	SubDomain     string     `json:"subDomain"`
	Locations     []string   `json:"locations" gorm:"serializer:json"`
	HTTPUser      string     `json:"httpUser"`
	HTTPPassword  string     `json:"httpPassword"`
	UseEncryption bool       `json:"useEncryption"`
	UseCompression bool      `json:"useCompression"`
	Enabled       bool       `json:"enabled" gorm:"default:true"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

// NewProxy 创建新代理
func NewProxy() *Proxy {
	return &Proxy{
		ID:        uuid.New().String(),
		Enabled:   true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// FRPCConfig 客户端配置
type FRPCConfig struct {
	ID              string     `json:"id" gorm:"primaryKey"`
	ServerAddr      string     `json:"serverAddr" gorm:"not null"`
	ServerPort      int        `json:"serverPort" gorm:"not null"`
	AuthMethod      string     `json:"authMethod"`
	AuthToken       string     `json:"authToken"`
	User            string     `json:"user"`
	Metadatas       map[string]string `json:"metadatas" gorm:"serializer:json"`
	Transport       TransportConfig   `json:"transport" gorm:"embedded"`
	WebServer       WebServerConfig   `json:"webServer" gorm:"embedded"`
	Log             LogConfig         `json:"log" gorm:"embedded"`
	Proxies         []Proxy           `json:"proxies" gorm:"foreignKey:ConfigID"`
	CreatedAt       time.Time         `json:"createdAt"`
	UpdatedAt       time.Time         `json:"updatedAt"`
}

// TransportConfig 传输配置
type TransportConfig struct {
	PoolCount               int    `json:"poolCount" gorm:"column:transport_pool_count"`
	TCPMux                  bool   `json:"tcpMux" gorm:"column:transport_tcp_mux"`
	TCPMuxKeepaliveInterval int    `json:"tcpMuxKeepaliveInterval" gorm:"column:transport_keepalive_interval"`
	HeartbeatInterval       int    `json:"heartbeatInterval" gorm:"column:transport_heartbeat_interval"`
	HeartbeatTimeout        int    `json:"heartbeatTimeout" gorm:"column:transport_heartbeat_timeout"`
	TLSEnable               bool   `json:"tlsEnable" gorm:"column:transport_tls_enable"`
}

// WebServerConfig Web服务器配置
type WebServerConfig struct {
	Addr     string `json:"addr" gorm:"column:web_addr"`
	Port     int    `json:"port" gorm:"column:web_port"`
	User     string `json:"user" gorm:"column:web_user"`
	Password string `json:"password" gorm:"column:web_password"`
}

// LogConfig 日志配置
type LogConfig struct {
	To       string `json:"to" gorm:"column:log_to"`
	Level    string `json:"level" gorm:"column:log_level"`
	MaxDays  int    `json:"maxDays" gorm:"column:log_max_days"`
	FilePath string `json:"filePath" gorm:"column:log_file_path"`
}

// FRPCRuntime 运行时信息
type FRPCRuntime struct {
	Status      FRPCStatus `json:"status"`
	PID         int        `json:"pid,omitempty"`
	StartTime   *time.Time `json:"startTime,omitempty"`
	StopTime    *time.Time `json:"stopTime,omitempty"`
	RestartCount int       `json:"restartCount"`
	LastError   string     `json:"lastError,omitempty"`
	Version     string     `json:"version,omitempty"`
}

// LogEntry 日志条目
type LogEntry struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	Timestamp time.Time `json:"timestamp" gorm:"index"`
	Level     string    `json:"level"`
	Message   string    `json:"message"`
	Source    string    `json:"source"`
}

// NewLogEntry 创建新日志条目
func NewLogEntry(level, message, source string) *LogEntry {
	return &LogEntry{
		ID:        uuid.New().String(),
		Timestamp: time.Now(),
		Level:     level,
		Message:   message,
		Source:    source,
	}
}

// ToTOML 生成 TOML 配置
func (c *FRPCConfig) ToTOML() string {
	// 实现 TOML 生成逻辑
	return ""
}

// FromTOML 从 TOML 解析
func (c *FRPCConfig) FromTOML(data string) error {
	// 实现 TOML 解析逻辑
	return nil
}
