package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/frp-admin/frp-admin/internal/config"
	"github.com/frp-admin/frp-admin/internal/logger"
	"github.com/frp-admin/frp-admin/internal/model"
	"github.com/frp-admin/frp-admin/internal/utils"
)

// ConfigService 配置服务接口
type ConfigService interface {
	GetStructured(ctx context.Context) (*model.StructuredConfig, error)
	SaveStructured(ctx context.Context, cfg *model.StructuredConfig) error
	GetRaw(ctx context.Context) (string, error)
	SaveRaw(ctx context.Context, content string) error
}

// configService 配置服务实现
type configService struct {
	configPath string
}

// NewConfigService 创建配置服务
func NewConfigService(cfg *config.Config) ConfigService {
	return &configService{
		configPath: cfg.FRPC.ConfigPath,
	}
}

func (s *configService) GetStructured(ctx context.Context) (*model.StructuredConfig, error) {
	content, err := s.readConfigFile()
	if err != nil {
		if os.IsNotExist(err) {
			// 返回默认配置
			return model.DefaultStructuredConfig(), nil
		}
		return nil, err
	}

	return model.ParseStructuredConfig(content)
}

func (s *configService) SaveStructured(ctx context.Context, cfg *model.StructuredConfig) error {
	// 验证配置
	if err := s.validateConfig(cfg); err != nil {
		return err
	}

	// 生成TOML
	toml := cfg.ToTOML()

	// 写入文件
	return s.writeConfigFile(toml)
}

func (s *configService) GetRaw(ctx context.Context) (string, error) {
	return s.readConfigFile()
}

func (s *configService) SaveRaw(ctx context.Context, content string) error {
	return s.writeConfigFile(content)
}

func (s *configService) readConfigFile() (string, error) {
	data, err := os.ReadFile(s.configPath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (s *configService) writeConfigFile(content string) error {
	// 确保目录存在
	dir := filepath.Dir(s.configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建配置目录失败: %w", err)
	}

	// 写入文件
	if err := os.WriteFile(s.configPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}

	logger.Infof("配置文件已保存: %s", s.configPath)
	return nil
}

func (s *configService) validateConfig(cfg *model.StructuredConfig) error {
	// 验证服务器地址
	if cfg.Server.Addr == "" {
		return fmt.Errorf("服务器地址不能为空")
	}
	if cfg.Server.Port <= 0 || cfg.Server.Port > 65535 {
		return fmt.Errorf("服务器端口无效")
	}

	// 验证认证信息
	if cfg.Auth.Method == "token" && cfg.Auth.Token == "" {
		return fmt.Errorf("Token 不能为空")
	}

	// 验证代理配置
	for _, proxy := range cfg.Proxies {
		if err := utils.ValidateProxyName(proxy.Name); err != nil {
			return fmt.Errorf("代理 '%s' 名称无效: %v", proxy.Name, err)
		}

		if proxy.LocalIP == "" {
			return fmt.Errorf("代理 '%s' 本地IP不能为空", proxy.Name)
		}

		if proxy.LocalPort <= 0 || proxy.LocalPort > 65535 {
			return fmt.Errorf("代理 '%s' 本地端口无效", proxy.Name)
		}

		// 验证特定类型的配置
		switch proxy.Type {
		case "tcp", "udp":
			if proxy.RemotePort <= 0 || proxy.RemotePort > 65535 {
				return fmt.Errorf("代理 '%s' 远程端口无效", proxy.Name)
			}
		case "http", "https":
			if len(proxy.CustomDomains) == 0 && proxy.SubDomain == "" {
				return fmt.Errorf("代理 '%s' HTTP/HTTPS类型需要设置域名", proxy.Name)
			}
			for _, domain := range proxy.CustomDomains {
				if err := utils.ValidateDomain(domain); err != nil {
					return fmt.Errorf("代理 '%s' 域名 '%s' 无效: %v", proxy.Name, domain, err)
				}
			}
		}
	}

	return nil
}
