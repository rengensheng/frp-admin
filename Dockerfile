# 构建阶段
FROM golang:1.21-alpine AS builder

# 安装构建依赖
RUN apk add --no-cache git make

# 设置工作目录
WORKDIR /app

# 复制依赖文件
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 构建
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o frp-admin ./cmd/server

# 运行阶段
FROM alpine:latest

# 安装运行时依赖
RUN apk add --no-cache ca-certificates tzdata

# 创建非root用户
RUN addgroup -g 1000 frpadmin && \
    adduser -D -u 1000 -G frpadmin frpadmin

# 设置工作目录
WORKDIR /app

# 创建必要目录
RUN mkdir -p /app/configs /app/logs /app/data && \
    chown -R frpadmin:frpadmin /app

# 复制构建产物
COPY --from=builder /app/frp-admin /app/
COPY --from=builder /app/configs/*.yaml /app/configs/
COPY --from=builder /app/configs/*.toml /app/configs/

# 设置权限
RUN chown -R frpadmin:frpadmin /app

# 切换到非root用户
USER frpadmin

# 暴露端口
EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/api/v1/status || exit 1

# 启动命令
ENTRYPOINT ["/app/frp-admin"]
CMD ["--config", "/app/configs/config.yaml"]
