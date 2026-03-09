export * from './config'

export interface FRPCStatus {
  status: 'stopped' | 'starting' | 'running' | 'stopping' | 'error'
  pid?: number
  startTime?: string
  stopTime?: string
  restartCount: number
  lastError?: string
  version?: string
}

export interface LogEntry {
  id: string
  timestamp: string
  level: 'debug' | 'info' | 'warn' | 'error'
  message: string
  source: string
}

export interface APIResponse<T = unknown> {
  code: number
  message: string
  data?: T
}

export interface ListResponse<T> {
  total: number
  list: T[]
}

export interface WebSocketMessage {
  type: 'log' | 'ping' | 'pong'
  payload: unknown
}
