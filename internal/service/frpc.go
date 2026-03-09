package service

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/frp-admin/frp-admin/internal/config"
	"github.com/frp-admin/frp-admin/internal/logger"
	"github.com/frp-admin/frp-admin/internal/model"
	"github.com/frp-admin/frp-admin/internal/repository"
)

// FRPCService FRPC服务接口
type FRPCService interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context, force bool) error
	Restart(ctx context.Context) error
	GetStatus(ctx context.Context) (*model.FRPCRuntime, error)
	GetConfig(ctx context.Context) (string, error)
	SaveConfig(ctx context.Context, content string) error
	GetLogs(ctx context.Context, page, pageSize int) ([]*model.LogEntry, int64, error)
	SubscribeLogs() chan *model.LogEntry
	UnsubscribeLogs(ch chan *model.LogEntry)
}

// frpcService FRPC服务实现
type frpcService struct {
	config     *config.Config
	configRepo repository.ConfigRepository
	logRepo    repository.LogRepository

	mu       sync.RWMutex
	cmd      *exec.Cmd
	runtime  *model.FRPCRuntime
	logBuffer *LogBuffer

	// WebSocket订阅者
	subscribers   map[chan *model.LogEntry]struct{}
	subMu         sync.RWMutex
}

// LogBuffer 日志缓冲区
type LogBuffer struct {
	mu      sync.RWMutex
	entries []*model.LogEntry
	maxSize int
}

// NewLogBuffer 创建日志缓冲区
func NewLogBuffer(maxSize int) *LogBuffer {
	return &LogBuffer{
		entries: make([]*model.LogEntry, 0, maxSize),
		maxSize: maxSize,
	}
}

func (b *LogBuffer) Add(entry *model.LogEntry) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.entries = append(b.entries, entry)
	if len(b.entries) > b.maxSize {
		b.entries = b.entries[1:]
	}
}

func (b *LogBuffer) GetAll() []*model.LogEntry {
	b.mu.RLock()
	defer b.mu.RUnlock()
	result := make([]*model.LogEntry, len(b.entries))
	copy(result, b.entries)
	return result
}

// NewFRPCService 创建FRPC服务
func NewFRPCService(
	cfg *config.Config,
	configRepo repository.ConfigRepository,
	logRepo repository.LogRepository,
) FRPCService {
	s := &frpcService{
		config:      cfg,
		configRepo:  configRepo,
		logRepo:     logRepo,
		runtime: &model.FRPCRuntime{
			Status: model.FRPCStatusStopped,
		},
		logBuffer:   NewLogBuffer(1000),
		subscribers: make(map[chan *model.LogEntry]struct{}),
	}

	// 加载运行时配置
	if _, err := s.loadConfigFile(); err != nil {
		logger.Warnf("加载配置文件失败: %v", err)
	}

	return s
}

func (s *frpcService) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.runtime.Status == model.FRPCStatusRunning {
		return fmt.Errorf("FRPC 已在运行")
	}

	// 检查配置文件
	if _, err := os.Stat(s.config.FRPC.ConfigPath); os.IsNotExist(err) {
		return fmt.Errorf("配置文件不存在: %s", s.config.FRPC.ConfigPath)
	}

	// 检查工作目录
	workDir := s.config.FRPC.WorkDir
	if workDir == "" {
		workDir = filepath.Dir(s.config.FRPC.ConfigPath)
	}

	s.runtime.Status = model.FRPCStatusStarting
	s.runtime.LastError = ""

	// 构建命令
	cmd := exec.Command(s.config.FRPC.BinaryPath, "-c", s.config.FRPC.ConfigPath)
	cmd.Dir = workDir
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}

	// 捕获输出
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		s.runtime.Status = model.FRPCStatusError
		s.runtime.LastError = err.Error()
		return fmt.Errorf("创建 stdout 管道失败: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		s.runtime.Status = model.FRPCStatusError
		s.runtime.LastError = err.Error()
		return fmt.Errorf("创建 stderr 管道失败: %w", err)
	}

	// 启动进程
	if err := cmd.Start(); err != nil {
		s.runtime.Status = model.FRPCStatusError
		s.runtime.LastError = err.Error()
		return fmt.Errorf("启动 FRPC 失败: %w", err)
	}

	s.cmd = cmd
	s.runtime.Status = model.FRPCStatusRunning
	s.runtime.PID = cmd.Process.Pid
	now := time.Now()
	s.runtime.StartTime = &now

	s.addLog("info", fmt.Sprintf("FRPC 启动成功，PID: %d", cmd.Process.Pid))
	logger.Infof("FRPC 启动成功，PID: %d", cmd.Process.Pid)

	// 异步读取输出
	go s.readOutput(stdout, false)
	go s.readOutput(stderr, true)
	go s.watchProcess()

	return nil
}

func (s *frpcService) Stop(ctx context.Context, force bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.runtime.Status != model.FRPCStatusRunning || s.cmd == nil {
		return fmt.Errorf("FRPC 未在运行")
	}

	s.runtime.Status = model.FRPCStatusStopping

	if force {
		// 强制终止进程组
		if err := syscall.Kill(-s.cmd.Process.Pid, syscall.SIGKILL); err != nil {
			logger.Warnf("强制终止 FRPC 失败: %v", err)
		}
	} else {
		// 优雅关闭
		if runtime.GOOS == "windows" {
			s.cmd.Process.Kill()
		} else {
			// 发送中断信号到进程组
			syscall.Kill(-s.cmd.Process.Pid, syscall.SIGINT)
			// 等待一段时间后再强制终止
			go func() {
				time.Sleep(5 * time.Second)
				s.mu.Lock()
				if s.runtime.Status == model.FRPCStatusStopping {
					syscall.Kill(-s.cmd.Process.Pid, syscall.SIGKILL)
				}
				s.mu.Unlock()
			}()
		}
	}

	s.addLog("info", "FRPC 停止命令已发送")
	return nil
}

func (s *frpcService) Restart(ctx context.Context) error {
	if err := s.Stop(ctx, false); err != nil {
		logger.Warnf("停止 FRPC 失败: %v", err)
	}

	// 等待进程完全停止
	time.Sleep(time.Duration(s.config.FRPC.RestartDelay) * time.Second)

	return s.Start(ctx)
}

func (s *frpcService) GetStatus(ctx context.Context) (*model.FRPCRuntime, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	runtimeCopy := *s.runtime
	return &runtimeCopy, nil
}

func (s *frpcService) GetConfig(ctx context.Context) (string, error) {
	return s.loadConfigFile()
}

func (s *frpcService) SaveConfig(ctx context.Context, content string) error {
	configPath := s.config.FRPC.ConfigPath

	// 确保目录存在
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建配置目录失败: %w", err)
	}

	// 写入配置
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}

	s.addLog("info", "配置文件已更新")
	return nil
}

func (s *frpcService) GetLogs(ctx context.Context, page, pageSize int) ([]*model.LogEntry, int64, error) {
	return s.logRepo.List(ctx, "", page, pageSize)
}

func (s *frpcService) SubscribeLogs() chan *model.LogEntry {
	s.subMu.Lock()
	defer s.subMu.Unlock()

	ch := make(chan *model.LogEntry, 100)
	s.subscribers[ch] = struct{}{}

	// 发送历史日志
	go func() {
		history := s.logBuffer.GetAll()
		for _, entry := range history {
			select {
			case ch <- entry:
			default:
			}
		}
	}()

	return ch
}

func (s *frpcService) UnsubscribeLogs(ch chan *model.LogEntry) {
	s.subMu.Lock()
	defer s.subMu.Unlock()
	delete(s.subscribers, ch)
	close(ch)
}

// 内部方法

func (s *frpcService) readOutput(pipe interface{}, isStderr bool) {
	var scanner *bufio.Scanner
	if p, ok := pipe.(interface{ Read([]byte) (int, error) }); ok {
		scanner = bufio.NewScanner(p)
	} else {
		return
	}

	prefix := ""
	level := "info"
	if isStderr {
		prefix = "[ERR] "
		level = "error"
	}

	for scanner.Scan() {
		line := prefix + scanner.Text()
		s.addLog(level, line)
	}

	if err := scanner.Err(); err != nil {
		logger.Warnf("读取 FRPC 输出失败: %v", err)
	}
}

func (s *frpcService) watchProcess() {
	if s.cmd == nil {
		return
	}

	err := s.cmd.Wait()

	s.mu.Lock()
	defer s.mu.Unlock()

	stopTime := time.Now()
	s.runtime.StopTime = &stopTime

	if err != nil {
		s.runtime.Status = model.FRPCStatusError
		s.runtime.LastError = err.Error()
		s.addLog("error", fmt.Sprintf("FRPC 异常退出: %v", err))
		logger.Errorf("FRPC 异常退出: %v", err)
	} else {
		s.runtime.Status = model.FRPCStatusStopped
		s.addLog("info", "FRPC 已停止")
		logger.Info("FRPC 已停止")
	}

	s.runtime.PID = 0
	s.runtime.StartTime = nil
	s.cmd = nil
}

func (s *frpcService) addLog(level, message string) {
	entry := model.NewLogEntry(level, message, "frpc")

	// 添加到缓冲区
	s.logBuffer.Add(entry)

	// 保存到仓库
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s.logRepo.Create(ctx, entry)

	// 广播给订阅者
	s.subMu.RLock()
	for ch := range s.subscribers {
		select {
		case ch <- entry:
		default:
			// 通道满了，跳过
		}
	}
	s.subMu.RUnlock()
}

func (s *frpcService) loadConfigFile() (string, error) {
	data, err := os.ReadFile(s.config.FRPC.ConfigPath)
	if err != nil {
		if os.IsNotExist(err) {
			return s.getDefaultConfig(), nil
		}
		return "", err
	}
	return string(data), nil
}

func (s *frpcService) getDefaultConfig() string {
	return `# FRP 客户端配置
serverAddr = "127.0.0.1"
serverPort = 7000

auth.method = "token"
auth.token = "your_token_here"

# SSH 服务示例
[[proxies]]
name = "ssh"
type = "tcp"
localIP = "127.0.0.1"
localPort = 22
remotePort = 6000
`
}
