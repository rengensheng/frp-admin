import request from '@/utils/request'
import type { APIResponse, FRPCStatus, ConfigResponse, LogEntry, ListResponse } from '@/types'

export const frpcApi = {
  // 获取状态
  getStatus(): Promise<APIResponse<FRPCStatus>> {
    return request.get('/api/v1/status')
  },

  // 启动
  start(): Promise<APIResponse<null>> {
    return request.post('/api/v1/control/start', {})
  },

  // 停止
  stop(force = false): Promise<APIResponse<null>> {
    return request.post('/api/v1/control/stop', { force })
  },

  // 重启
  restart(): Promise<APIResponse<null>> {
    return request.post('/api/v1/control/restart', {})
  },

  // 获取配置
  getConfig(): Promise<APIResponse<ConfigResponse>> {
    return request.get('/api/v1/config')
  },

  // 保存配置
  saveConfig(content: string): Promise<APIResponse<null>> {
    return request.post('/api/v1/config', { content })
  },

  // 获取日志
  getLogs(page = 1, pageSize = 50): Promise<APIResponse<ListResponse<LogEntry>>> {
    return request.get('/api/v1/logs', {
      params: { page, pageSize }
    })
  }
}
