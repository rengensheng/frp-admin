package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config 应用配置
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Logger   LoggerConfig   `yaml:"logger"`
	FRPC     FRPCConfig     `yaml:"frpc"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	Mode         string `yaml:"mode"`
	ReadTimeout  int    `yaml:"read_timeout"`
	WriteTimeout int    `yaml:"write_timeout"`
}

// LoggerConfig 日志配置
type LoggerConfig struct {
	Level      string `yaml:"level"`
	Format     string `yaml:"format"`
	Output     string `yaml:"output"`
	FilePath   string `yaml:"file_path"`
	MaxSize    int    `yaml:"max_size"`
	MaxAge     int    `yaml:"max_age"`
	MaxBackups int    `yaml:"max_backups"`
}

// FRPCConfig FRPC配置
type FRPCConfig struct {
	BinaryPath   string `yaml:"binary_path"`
	ConfigPath   string `yaml:"config_path"`
	WorkDir      string `yaml:"work_dir"`
	AutoStart    bool   `yaml:"auto_start"`
	RestartDelay int    `yaml:"restart_delay"`
}

var globalConfig *Config

// Load 加载配置
func Load(configPath string) (*Config, error) {
	cfg := &Config{}
	
	// 设置默认值
	setDefaults(cfg)

	// 读取配置文件
	if configPath == "" {
		configPath = "./configs/config.yaml"
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// 配置文件不存在时使用默认配置
			globalConfig = cfg
			return cfg, nil
		}
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}

	// 验证配置
	if err := validate(cfg); err != nil {
		return nil, fmt.Errorf("配置验证失败: %w", err)
	}

	globalConfig = cfg
	return cfg, nil
}

// Get 获取全局配置
func Get() *Config {
	if globalConfig == nil {
		panic("配置未加载")
	}
	return globalConfig
}

// setDefaults 设置默认值
func setDefaults(cfg *Config) {
	// Server defaults
	cfg.Server.Host = "0.0.0.0"
	cfg.Server.Port = 8080
	cfg.Server.Mode = "release"
	cfg.Server.ReadTimeout = 30
	cfg.Server.WriteTimeout = 30

	// Logger defaults
	cfg.Logger.Level = "info"
	cfg.Logger.Format = "json"
	cfg.Logger.Output = "stdout"
	cfg.Logger.FilePath = "./logs/frp-admin.log"
	cfg.Logger.MaxSize = 100
	cfg.Logger.MaxAge = 30
	cfg.Logger.MaxBackups = 10

	// FRPC defaults
	cfg.FRPC.BinaryPath = "frpc"
	cfg.FRPC.ConfigPath = "./configs/frpc.toml"
	cfg.FRPC.WorkDir = "./"
	cfg.FRPC.AutoStart = false
	cfg.FRPC.RestartDelay = 5
}

// validate 验证配置
func validate(cfg *Config) error {
	if cfg.Server.Port <= 0 || cfg.Server.Port > 65535 {
		return fmt.Errorf("无效的端口号: %d", cfg.Server.Port)
	}

	validLevels := []string{"debug", "info", "warn", "error", "fatal"}
	if !contains(validLevels, cfg.Logger.Level) {
		return fmt.Errorf("无效的日志级别: %s", cfg.Logger.Level)
	}

	return nil
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
