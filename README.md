# FRP Admin

一个工程化的 FRP (Fast Reverse Proxy) 可视化管理工具，采用分层架构设计，支持配置管理、进程控制和实时日志查看。

## 特性

- 🏗️ **工程化架构** - 分层设计（Handler/Service/Repository），依赖注入
- 🎨 **现代化前端** - Vue3 + TypeScript + Vite + Naive UI
- 📦 **单文件部署** - 使用 Go embed 嵌入前端，单二进制文件部署
- 📝 **配置管理** - 可视化配置界面，支持自动检测
- ▶️ **进程控制** - 启动/停止/重启 FRPC 服务
- 📊 **实时日志** - WebSocket 实时推送，支持过滤和导出
- 🔍 **自动检测** - 端口检测、服务监听检测、网络信息获取
- 🐳 **容器化支持** - Dockerfile 和 docker-compose 支持
- 📊 **结构化日志** - Zap 日志库，支持 JSON/Console 格式

## 项目结构

```
frp-admin/
├── cmd/server/           # 应用程序入口
│   └── main.go
├── internal/             # 内部代码
│   ├── config/          # 配置管理
│   ├── handler/         # HTTP 处理器
│   ├── logger/          # 日志系统
│   ├── middleware/      # Gin 中间件
│   ├── model/           # 数据模型
│   ├── repository/      # 数据访问层
│   └── service/         # 业务逻辑层
├── web/                  # 前端代码
│   ├── src/
│   │   ├── api/        # API 接口
│   │   ├── components/ # 公共组件
│   │   ├── router/     # 路由配置
│   │   ├── stores/     # Pinia 状态管理
│   │   ├── utils/      # 工具函数
│   │   └── views/      # 页面组件
│   ├── package.json
│   └── vite.config.ts
├── configs/             # 配置文件
│   ├── config.yaml     # 应用配置
│   └── frpc.toml       # FRPC 配置
├── deployments/         # 部署配置
├── docs/                # 文档
├── Makefile            # 构建脚本
├── Dockerfile          # 容器镜像
└── docker-compose.yml  # Docker Compose
```

## 快速开始

### 前置要求

- Go 1.21+
- Node.js 18+
- frpc 可执行文件

### 安装依赖

```bash
# 后端依赖
make deps

# 前端依赖
cd web && npm install
```

### 开发运行

```bash
# 启动后端（端口 8080）
make dev

# 启动前端（端口 3000）
cd web && npm run dev
```

访问 http://localhost:3000

### 生产构建

```bash
# 构建前端 + 后端（自动嵌入）
make build

# 运行（单二进制文件，包含前端）
./build/frp-admin --config ./configs/config.yaml
```

### Docker 运行

```bash
# 构建镜像
make docker

# 运行容器
docker run -d \
  -p 8080:8080 \
  -v $(pwd)/configs:/app/configs \
  -v $(pwd)/logs:/app/logs \
  frp-admin:latest
```

## API 文档

### REST API

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/api/v1/status` | 获取 FRPC 状态 |
| POST | `/api/v1/control/start` | 启动 FRPC |
| POST | `/api/v1/control/stop` | 停止 FRPC |
| POST | `/api/v1/control/restart` | 重启 FRPC |
| GET | `/api/v1/config` | 获取配置 |
| POST | `/api/v1/config` | 保存配置 |
| GET | `/api/v1/logs` | 获取日志列表 |

### WebSocket

- **URL**: `ws://localhost:8080/ws/logs`
- **消息格式**: JSON

```json
{
  "type": "log",
  "payload": {
    "id": "uuid",
    "timestamp": "2024-01-01T00:00:00Z",
    "level": "info",
    "message": "log message",
    "source": "frpc"
  }
}
```

## 配置说明

### 应用配置 (configs/config.yaml)

```yaml
server:
  host: 0.0.0.0
  port: 8080
  mode: release

logger:
  level: info
  format: json
  output: stdout

frpc:
  binary_path: frpc
  config_path: ./configs/frpc.toml
  auto_start: false
```

### FRPC 配置 (configs/frpc.toml)

```toml
serverAddr = "your-server.com"
serverPort = 7000
auth.method = "token"
auth.token = "your_token"

[[proxies]]
name = "ssh"
type = "tcp"
localIP = "127.0.0.1"
localPort = 22
remotePort = 6000
```

## 开发指南

### 后端开发

```bash
# 运行测试
make test

# 代码格式化
make fmt

# 静态检查
make lint

# 完整检查
make check
```

### 前端开发

```bash
cd web

# 启动开发服务器
npm run dev

# 代码检查
npm run lint

# 格式化
npm run format

# 构建
npm run build
```

## 构建跨平台二进制

```bash
# 构建所有平台
make build-all

# 构建产物
# dist/frp-admin-linux-amd64
# dist/frp-admin-linux-arm64
# dist/frp-admin-darwin-amd64
# dist/frp-admin-darwin-arm64
# dist/frp-admin-windows-amd64.exe
```

## 许可证

MIT
