package repository

import (
	"context"
	"sync"

	"github.com/frp-admin/frp-admin/internal/model"
)

// ProxyRepository 代理存储接口
type ProxyRepository interface {
	Create(ctx context.Context, proxy *model.Proxy) error
	GetByID(ctx context.Context, id string) (*model.Proxy, error)
	GetByName(ctx context.Context, name string) (*model.Proxy, error)
	List(ctx context.Context, page, pageSize int) ([]*model.Proxy, int64, error)
	ListEnabled(ctx context.Context) ([]*model.Proxy, error)
	Update(ctx context.Context, proxy *model.Proxy) error
	Delete(ctx context.Context, id string) error
}

// ConfigRepository 配置存储接口
type ConfigRepository interface {
	Get(ctx context.Context) (*model.FRPCConfig, error)
	Save(ctx context.Context, config *model.FRPCConfig) error
}

// LogRepository 日志存储接口
type LogRepository interface {
	Create(ctx context.Context, entry *model.LogEntry) error
	List(ctx context.Context, level string, page, pageSize int) ([]*model.LogEntry, int64, error)
	Clear(ctx context.Context) error
}

// MemoryProxyRepository 内存代理存储
type MemoryProxyRepository struct {
	mu      sync.RWMutex
	proxies map[string]*model.Proxy
	byName  map[string]string
}

// NewMemoryProxyRepository 创建内存代理存储
func NewMemoryProxyRepository() *MemoryProxyRepository {
	return &MemoryProxyRepository{
		proxies: make(map[string]*model.Proxy),
		byName:  make(map[string]string),
	}
}

func (r *MemoryProxyRepository) Create(ctx context.Context, proxy *model.Proxy) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.proxies[proxy.ID] = proxy
	r.byName[proxy.Name] = proxy.ID
	return nil
}

func (r *MemoryProxyRepository) GetByID(ctx context.Context, id string) (*model.Proxy, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if proxy, ok := r.proxies[id]; ok {
		return proxy, nil
	}
	return nil, nil
}

func (r *MemoryProxyRepository) GetByName(ctx context.Context, name string) (*model.Proxy, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if id, ok := r.byName[name]; ok {
		return r.proxies[id], nil
	}
	return nil, nil
}

func (r *MemoryProxyRepository) List(ctx context.Context, page, pageSize int) ([]*model.Proxy, int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var list []*model.Proxy
	for _, p := range r.proxies {
		list = append(list, p)
	}

	total := int64(len(list))
	start := (page - 1) * pageSize
	end := start + pageSize
	if start > len(list) {
		return []*model.Proxy{}, total, nil
	}
	if end > len(list) {
		end = len(list)
	}
	return list[start:end], total, nil
}

func (r *MemoryProxyRepository) ListEnabled(ctx context.Context) ([]*model.Proxy, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var list []*model.Proxy
	for _, p := range r.proxies {
		if p.Enabled {
			list = append(list, p)
		}
	}
	return list, nil
}

func (r *MemoryProxyRepository) Update(ctx context.Context, proxy *model.Proxy) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if old, ok := r.proxies[proxy.ID]; ok && old.Name != proxy.Name {
		delete(r.byName, old.Name)
		r.byName[proxy.Name] = proxy.ID
	}
	r.proxies[proxy.ID] = proxy
	return nil
}

func (r *MemoryProxyRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if proxy, ok := r.proxies[id]; ok {
		delete(r.byName, proxy.Name)
		delete(r.proxies, id)
	}
	return nil
}

// MemoryConfigRepository 内存配置存储
type MemoryConfigRepository struct {
	mu     sync.RWMutex
	config *model.FRPCConfig
}

// NewMemoryConfigRepository 创建内存配置存储
func NewMemoryConfigRepository() *MemoryConfigRepository {
	return &MemoryConfigRepository{
		config: &model.FRPCConfig{},
	}
}

func (r *MemoryConfigRepository) Get(ctx context.Context) (*model.FRPCConfig, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.config, nil
}

func (r *MemoryConfigRepository) Save(ctx context.Context, config *model.FRPCConfig) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.config = config
	return nil
}

// MemoryLogRepository 内存日志存储
type MemoryLogRepository struct {
	mu      sync.RWMutex
	logs    []*model.LogEntry
	maxSize int
}

// NewMemoryLogRepository 创建内存日志存储
func NewMemoryLogRepository(maxSize int) *MemoryLogRepository {
	if maxSize <= 0 {
		maxSize = 1000
	}
	return &MemoryLogRepository{
		logs:    make([]*model.LogEntry, 0, maxSize),
		maxSize: maxSize,
	}
}

func (r *MemoryLogRepository) Create(ctx context.Context, entry *model.LogEntry) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.logs = append(r.logs, entry)
	if len(r.logs) > r.maxSize {
		r.logs = r.logs[len(r.logs)-r.maxSize:]
	}
	return nil
}

func (r *MemoryLogRepository) List(ctx context.Context, level string, page, pageSize int) ([]*model.LogEntry, int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var filtered []*model.LogEntry
	if level == "" {
		filtered = r.logs
	} else {
		for _, log := range r.logs {
			if log.Level == level {
				filtered = append(filtered, log)
			}
		}
	}

	total := int64(len(filtered))
	start := (page - 1) * pageSize
	end := start + pageSize
	if start > len(filtered) {
		return []*model.LogEntry{}, total, nil
	}
	if end > len(filtered) {
		end = len(filtered)
	}

	// 返回倒序
	result := make([]*model.LogEntry, 0, end-start)
	for i := len(filtered) - 1 - start; i >= len(filtered)-end && i >= 0; i-- {
		result = append(result, filtered[i])
	}

	return result, total, nil
}

func (r *MemoryLogRepository) Clear(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.logs = r.logs[:0]
	return nil
}
