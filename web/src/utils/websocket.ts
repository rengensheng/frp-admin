import { useAppStore } from '@/stores/app'
import type { WebSocketMessage, LogEntry } from '@/types'

export class WebSocketClient {
  private ws: WebSocket | null = null
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null
  private appStore = useAppStore()
  private url: string

  constructor() {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    this.url = `${protocol}//${window.location.host}/ws/logs`
  }

  connect() {
    if (this.ws?.readyState === WebSocket.OPEN) {
      return
    }

    try {
      this.ws = new WebSocket(this.url)

      this.ws.onopen = () => {
        console.log('WebSocket connected')
        this.appStore.setWsConnected(true)
        if (this.reconnectTimer) {
          clearTimeout(this.reconnectTimer)
          this.reconnectTimer = null
        }
      }

      this.ws.onmessage = (event) => {
        try {
          const msg: WebSocketMessage = JSON.parse(event.data)
          this.handleMessage(msg)
        } catch (error) {
          console.error('解析消息失败:', error)
        }
      }

      this.ws.onclose = () => {
        console.log('WebSocket disconnected')
        this.appStore.setWsConnected(false)
        this.scheduleReconnect()
      }

      this.ws.onerror = (error) => {
        console.error('WebSocket error:', error)
        this.appStore.setWsConnected(false)
      }
    } catch (error) {
      console.error('创建 WebSocket 失败:', error)
      this.scheduleReconnect()
    }
  }

  private handleMessage(msg: WebSocketMessage) {
    switch (msg.type) {
      case 'log':
        this.appStore.addLog(msg.payload as LogEntry)
        break
      case 'ping':
        // 心跳
        break
    }
  }

  private scheduleReconnect() {
    if (this.reconnectTimer) {
      return
    }
    this.reconnectTimer = setTimeout(() => {
      this.connect()
    }, 3000)
  }

  disconnect() {
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer)
      this.reconnectTimer = null
    }
    if (this.ws) {
      this.ws.close()
      this.ws = null
    }
  }
}

export const wsClient = new WebSocketClient()
