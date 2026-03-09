import request from '@/utils/request'
import type { 
  APIResponse, 
  StructuredConfig, 
  RawConfigResponse,
  PortCheckResult,
  ProxyCheckResult,
  NetworkInfo
} from '@/types'

export const configApi = {
  // 获取结构化配置
  getStructured(): Promise<APIResponse<StructuredConfig>> {
    return request.get('/api/v1/config/structured')
  },

  // 保存结构化配置
  saveStructured(config: StructuredConfig): Promise<APIResponse<null>> {
    return request.post('/api/v1/config/structured', config)
  },

  // 获取原始配置
  getRaw(): Promise<APIResponse<RawConfigResponse>> {
    return request.get('/api/v1/config/raw')
  },

  // 保存原始配置
  saveRaw(content: string): Promise<APIResponse<null>> {
    return request.post('/api/v1/config/raw', { content })
  }
}

export const detectorApi = {
  // 检查端口
  checkPort(port: number): Promise<APIResponse<PortCheckResult>> {
    return request.get('/api/v1/detect/port', {
      params: { port }
    })
  },

  // 检查服务器
  checkServer(host: string, port: number): Promise<APIResponse<{ reachable: boolean; error?: string }>> {
    return request.get('/api/v1/detect/server', {
      params: { host, port }
    })
  },

  // 检查代理配置
  checkProxy(localIP: string, localPort: number): Promise<APIResponse<ProxyCheckResult>> {
    return request.post('/api/v1/detect/proxy', {
      localIP,
      localPort
    })
  },

  // 获取网络信息
  getNetworkInfo(): Promise<APIResponse<NetworkInfo>> {
    return request.get('/api/v1/detect/network')
  }
}
