package handler

import (
	"net/http"
	"time"

	"github.com/frp-admin/frp-admin/internal/logger"
	"github.com/frp-admin/frp-admin/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

// WebSocketLogs WebSocket日志推送
func (h *Handler) WebSocketLogs(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		logger.Warnf("WebSocket升级失败: %v", err)
		return
	}
	defer conn.Close()

	// 订阅日志
	logChan := h.frpcService.SubscribeLogs()
	defer h.frpcService.UnsubscribeLogs(logChan)

	// 发送心跳
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// 读取客户端消息（用于检测连接状态）
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					logger.Warnf("WebSocket读取错误: %v", err)
				}
				return
			}
		}
	}()

	for {
		select {
		case entry, ok := <-logChan:
			if !ok {
				return
			}

			msg := model.WebSocketMessage{
				Type:    "log",
				Payload: entry,
			}

			if err := conn.WriteJSON(msg); err != nil {
				logger.Warnf("WebSocket写入失败: %v", err)
				return
			}

		case <-ticker.C:
			if err := conn.WriteJSON(model.WebSocketMessage{
				Type:    "ping",
				Payload: time.Now().Unix(),
			}); err != nil {
				return
			}

		case <-done:
			return
		}
	}
}
