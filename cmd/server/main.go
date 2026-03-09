package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/frp-admin/frp-admin/internal/config"
	"github.com/frp-admin/frp-admin/internal/handler"
	"github.com/frp-admin/frp-admin/internal/logger"
	"github.com/frp-admin/frp-admin/internal/middleware"
	"github.com/frp-admin/frp-admin/internal/repository"
	"github.com/frp-admin/frp-admin/internal/service"
	"github.com/gin-gonic/gin"
)

//go:embed web/dist/*
//go:embed web/dist/assets/*
var webFS embed.FS

var (
	configPath string
	version    = "dev"
	commit     = "unknown"
	date       = "unknown"
	showVersion bool
)

func main() {
	// 解析命令行参数
	flag.StringVar(&configPath, "config", "", "配置文件路径")
	flag.BoolVar(&showVersion, "version", false, "显示版本信息")
	flag.Parse()

	if showVersion {
		fmt.Printf("FRP Admin Server\n")
		fmt.Printf("  Version:   %s\n", version)
		fmt.Printf("  Commit:    %s\n", commit)
		fmt.Printf("  BuildDate: %s\n", date)
		return
	}

	// 加载配置
	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载配置失败: %v\n", err)
		os.Exit(1)
	}

	// 初始化日志
	if err := logger.Init(&cfg.Logger); err != nil {
		fmt.Fprintf(os.Stderr, "初始化日志失败: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Infof("FRP Admin Server 启动中...")
	logger.Infof("版本: %s, Commit: %s", version, commit)

	// 设置Gin模式
	gin.SetMode(cfg.Server.Mode)

	// 创建Gin引擎
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())
	r.Use(middleware.ErrorHandler())

	// 初始化依赖
	configRepo := repository.NewMemoryConfigRepository()
	logRepo := repository.NewMemoryLogRepository(10000)
	
	// 服务层
	frpcService := service.NewFRPCService(cfg, configRepo, logRepo)
	configService := service.NewConfigService(cfg)
	detectorService := service.NewDetectorService()
	
	// 处理器
	h := handler.NewHandler(frpcService)
	configHandler := handler.NewConfigHandler(configService)
	detectorHandler := handler.NewDetectorHandler(detectorService)

	// 注册API路由
	api := r.Group("/api/v1")
	{
		h.RegisterRoutes(r)
		configHandler.RegisterConfigRoutes(api)
		detectorHandler.RegisterDetectorRoutes(api)
	}

	// 嵌入的静态文件服务
	staticFS, err := fs.Sub(webFS, "web/dist")
	if err != nil {
		logger.Fatalf("无法加载嵌入的静态文件: %v", err)
	}

	// 静态文件路由 - 处理根路径
	r.GET("/", func(c *gin.Context) {
		serveIndexHTML(c)
	})
	
	// 处理 assets 目录下的静态文件
	r.GET("/assets/*filepath", func(c *gin.Context) {
		filepath := c.Param("filepath")
		// 移除开头的 /
		if strings.HasPrefix(filepath, "/") {
			filepath = filepath[1:]
		}
		serveStaticFile(c, staticFS, "assets/" + filepath)
	})
	
	// 处理其他前端路由（如 /config, /logs 等）
	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		
		// API 请求不处理
		if strings.HasPrefix(path, "/api") || strings.HasPrefix(path, "/ws") {
			c.JSON(404, gin.H{"code": 404, "message": "API not found"})
			return
		}
		
		// 已处理的 assets 不应该到这里，但做双重保险
		if strings.HasPrefix(path, "/assets/") {
			filepath := strings.TrimPrefix(path, "/")
			serveStaticFile(c, staticFS, filepath)
			return
		}
		
		// 根路径已处理
		if path == "/" {
			serveIndexHTML(c)
			return
		}
		
		// 检查是否是文件请求（有扩展名）
		if hasExtension(path) {
			// 尝试提供静态文件
			filepath := strings.TrimPrefix(path, "/")
			serveStaticFile(c, staticFS, filepath)
		} else {
			// 是前端路由，返回 index.html
			serveIndexHTML(c)
		}
	})

	// 创建HTTP服务器
	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// 启动服务器
	go func() {
		logger.Infof("HTTP服务器启动于 %s", srv.Addr)
		logger.Infof("Web界面地址: http://%s:%d", cfg.Server.Host, cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("启动服务器失败: %v", err)
		}
	}()

	// 等待退出信号
	<-quit
	logger.Info("正在关闭服务器...")

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Errorf("服务器关闭失败: %v", err)
	}

	// 停止FRPC
	if err := frpcService.Stop(ctx, true); err != nil {
		logger.Warnf("停止FRPC失败: %v", err)
	}

	logger.Info("服务器已安全退出")
}

// serveStaticFile 提供静态文件
func serveStaticFile(c *gin.Context, staticFS fs.FS, path string) {
	// 尝试打开文件
	file, err := staticFS.Open(path)
	if err != nil {
		c.Status(404)
		return
	}
	defer file.Close()
	
	// 获取文件信息
	stat, err := file.Stat()
	if err != nil {
		c.Status(500)
		return
	}
	
	if stat.IsDir() {
		c.Status(404)
		return
	}
	
	// 设置 Content-Type
	contentType := getContentType(path)
	c.Header("Content-Type", contentType)
	c.Header("Cache-Control", "public, max-age=31536000") // 静态资源缓存1年
	
	// 提供文件
	http.ServeContent(c.Writer, c.Request, path, stat.ModTime(), file.(io.ReadSeeker))
}

// serveIndexHTML 返回 index.html
func serveIndexHTML(c *gin.Context) {
	content, err := webFS.ReadFile("web/dist/index.html")
	if err != nil {
		c.String(500, "Internal Server Error")
		return
	}
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Header("Cache-Control", "no-cache")
	c.String(200, string(content))
}

// hasExtension 检查路径是否有文件扩展名
func hasExtension(path string) bool {
	// 移除查询参数
	if idx := strings.Index(path, "?"); idx != -1 {
		path = path[:idx]
	}
	// 检查最后一部分是否有扩展名
	parts := strings.Split(path, "/")
	if len(parts) == 0 {
		return false
	}
	lastPart := parts[len(parts)-1]
	return strings.Contains(lastPart, ".")
}

// getContentType 根据文件扩展名获取 Content-Type
func getContentType(filename string) string {
	lower := strings.ToLower(filename)
	
	switch {
	case strings.HasSuffix(lower, ".html"):
		return "text/html; charset=utf-8"
	case strings.HasSuffix(lower, ".js"):
		return "application/javascript; charset=utf-8"
	case strings.HasSuffix(lower, ".mjs"):
		return "application/javascript; charset=utf-8"
	case strings.HasSuffix(lower, ".css"):
		return "text/css; charset=utf-8"
	case strings.HasSuffix(lower, ".json"):
		return "application/json"
	case strings.HasSuffix(lower, ".png"):
		return "image/png"
	case strings.HasSuffix(lower, ".jpg"), strings.HasSuffix(lower, ".jpeg"):
		return "image/jpeg"
	case strings.HasSuffix(lower, ".gif"):
		return "image/gif"
	case strings.HasSuffix(lower, ".svg"):
		return "image/svg+xml"
	case strings.HasSuffix(lower, ".ico"):
		return "image/x-icon"
	case strings.HasSuffix(lower, ".woff"):
		return "font/woff"
	case strings.HasSuffix(lower, ".woff2"):
		return "font/woff2"
	case strings.HasSuffix(lower, ".ttf"):
		return "font/ttf"
	case strings.HasSuffix(lower, ".eot"):
		return "application/vnd.ms-fontobject"
	case strings.HasSuffix(lower, ".map"):
		return "application/json"
	default:
		return "application/octet-stream"
	}
}
