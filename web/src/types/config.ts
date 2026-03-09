export interface ServerSettings {
  addr: string
  port: number
  user?: string
}

export interface AuthSettings {
  method: string
  token?: string
  user?: string
}

export interface TransportSettings {
  poolCount: number
  tcpMux: boolean
  tcpMuxKeepaliveInterval: number
  heartbeatInterval: number
  heartbeatTimeout: number
  tlsEnable: boolean
}

export interface LogSettings {
  to: string
  level: string
  maxDays: number
}

export interface WebServerSettings {
  addr?: string
  port?: number
  user?: string
  password?: string
  enable: boolean
}

export interface ProxySettings {
  id: string
  name: string
  type: 'tcp' | 'udp' | 'http' | 'https' | 'stcp' | 'xtcp'
  localIP: string
  localPort: number
  remotePort?: number
  customDomains?: string[]
  subDomain?: string
  locations?: string[]
  httpUser?: string
  httpPassword?: string
  useEncryption: boolean
  useCompression: boolean
}

export interface StructuredConfig {
  server: ServerSettings
  auth: AuthSettings
  transport: TransportSettings
  log: LogSettings
  webServer: WebServerSettings
  proxies: ProxySettings[]
}

export interface RawConfigResponse {
  content: string
}

export interface PortCheckResult {
  port: number
  available: boolean
  listening: boolean
  message: string
}

export interface ProxyCheckResult {
  localIP: string
  localPort: number
  portAvailable: boolean
  listening: boolean
  issues: string[]
  suggestions: string[]
}

export interface NetworkInfo {
  localIPs: string[]
  hostname: string
  recommendIP: string
}
