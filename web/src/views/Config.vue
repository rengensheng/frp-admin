<template>
  <div class="config-page">
    <n-tabs v-model:value="activeTab" type="line" animated>
      <!-- 可视化配置 -->
      <n-tab-pane name="visual" tab="可视化配置">
        <n-space vertical size="large">
          <!-- 服务器配置 -->
          <n-card title="服务器配置" size="small">
            <n-grid :cols="3" :x-gap="16">
              <n-grid-item>
                <n-form-item label="服务器地址">
                  <n-input 
                    v-model:value="config.server.addr" 
                    placeholder="frp服务器地址"
                  />
                </n-form-item>
              </n-grid-item>
              <n-grid-item>
                <n-form-item label="服务器端口">
                  <n-input-number 
                    v-model:value="config.server.port" 
                    :min="1" 
                    :max="65535"
                    style="width: 100%"
                  />
                </n-form-item>
              </n-grid-item>
              <n-grid-item>
                <n-form-item label="认证Token">
                  <n-input 
                    v-model:value="config.auth.token" 
                    type="password"
                    placeholder="身份验证令牌"
                    show-password-on="click"
                  />
                </n-form-item>
              </n-grid-item>
            </n-grid>
            
            <!-- 连接检测 -->
            <n-space>
              <n-button 
                size="small" 
                :loading="checkingServer"
                @click="checkServerConnection"
              >
                <template #icon>
                  <n-icon><wifi-outline /></n-icon>
                </template>
                检测连接
              </n-button>
              <n-tag v-if="serverCheckResult" :type="serverCheckResult.reachable ? 'success' : 'error'" size="small">
                {{ serverCheckResult.reachable ? '连接正常' : '连接失败' }}
              </n-tag>
            </n-space>
          </n-card>

          <!-- 代理规则列表 -->
          <n-card title="代理规则" size="small">
            <template #header-extra>
              <n-button type="primary" size="small" @click="showAddProxyModal = true">
                <template #icon>
                  <n-icon><add-outline /></n-icon>
                </template>
                添加代理
              </n-button>
            </template>

            <n-data-table
              :columns="proxyColumns"
              :data="config.proxies"
              :bordered="false"
              :single-line="false"
              size="small"
            />
          </n-card>

          <!-- 高级设置 -->
          <n-card title="高级设置" size="small">
            <n-collapse>
              <n-collapse-item title="传输配置" name="transport">
                <n-grid :cols="3" :x-gap="16">
                  <n-grid-item>
                    <n-form-item label="连接池大小">
                      <n-input-number v-model:value="config.transport.poolCount" :min="1" style="width: 100%" />
                    </n-form-item>
                  </n-grid-item>
                  <n-grid-item>
                    <n-form-item label="心跳间隔(秒)">
                      <n-input-number v-model:value="config.transport.heartbeatInterval" :min="1" style="width: 100%" />
                    </n-form-item>
                  </n-grid-item>
                  <n-grid-item>
                    <n-form-item label="心跳超时(秒)">
                      <n-input-number v-model:value="config.transport.heartbeatTimeout" :min="1" style="width: 100%" />
                    </n-form-item>
                  </n-grid-item>
                </n-grid>
                <n-space>
                  <n-checkbox v-model:checked="config.transport.tcpMux">启用TCP多路复用</n-checkbox>
                  <n-checkbox v-model:checked="config.transport.tlsEnable">启用TLS加密</n-checkbox>
                </n-space>
              </n-collapse-item>
              
              <n-collapse-item title="日志配置" name="log">
                <n-grid :cols="3" :x-gap="16">
                  <n-grid-item>
                    <n-form-item label="日志输出">
                      <n-select v-model:value="config.log.to" :options="logOutputOptions" />
                    </n-form-item>
                  </n-grid-item>
                  <n-grid-item>
                    <n-form-item label="日志级别">
                      <n-select v-model:value="config.log.level" :options="logLevelOptions" />
                    </n-form-item>
                  </n-grid-item>
                  <n-grid-item>
                    <n-form-item label="保留天数">
                      <n-input-number v-model:value="config.log.maxDays" :min="1" style="width: 100%" />
                    </n-form-item>
                  </n-grid-item>
                </n-grid>
              </n-collapse-item>

              <n-collapse-item title="Web管理界面" name="webserver">
                <n-space vertical>
                  <n-checkbox v-model:checked="config.webServer.enable">启用Web管理界面</n-checkbox>
                  <n-grid v-if="config.webServer.enable" :cols="3" :x-gap="16">
                    <n-grid-item>
                      <n-form-item label="监听地址">
                        <n-input v-model:value="config.webServer.addr" placeholder="127.0.0.1" />
                      </n-form-item>
                    </n-grid-item>
                    <n-grid-item>
                      <n-form-item label="端口">
                        <n-input-number v-model:value="config.webServer.port" :min="1" :max="65535" style="width: 100%" />
                      </n-form-item>
                    </n-grid-item>
                    <n-grid-item>
                      <n-form-item label="用户名">
                        <n-input v-model:value="config.webServer.user" />
                      </n-form-item>
                    </n-grid-item>
                  </n-grid>
                </n-space>
              </n-collapse-item>
            </n-collapse>
          </n-card>

          <!-- 保存按钮 -->
          <n-space justify="center">
            <n-button type="primary" size="large" :loading="saving" @click="saveConfig">
              <template #icon>
                <n-icon><save-outline /></n-icon>
              </template>
              保存配置
            </n-button>
            <n-button size="large" @click="resetConfig">
              <template #icon>
                <n-icon><refresh-outline /></n-icon>
              </template>
              重置
            </n-button>
          </n-space>
        </n-space>
      </n-tab-pane>

      <!-- 原始配置 -->
      <n-tab-pane name="raw" tab="原始配置(TOML)">
        <n-space vertical>
          <n-alert type="info" :show-icon="false">
            高级用户可以在此处直接编辑 TOML 配置文件
          </n-alert>
          <n-input
            v-model:value="rawConfig"
            type="textarea"
            :rows="30"
            placeholder="TOML配置内容"
            class="raw-config-editor"
          />
          <n-space justify="center">
            <n-button type="primary" :loading="savingRaw" @click="saveRawConfig">
              保存原始配置
            </n-button>
          </n-space>
        </n-space>
      </n-tab-pane>
    </n-tabs>

    <!-- 添加/编辑代理弹窗 -->
    <n-modal
      v-model:show="showAddProxyModal"
      :title="editingProxy ? '编辑代理' : '添加代理'"
      preset="card"
      style="width: 600px"
    >
      <n-form :model="proxyForm" label-placement="left" label-width="100">
        <n-form-item label="代理名称" required>
          <n-input v-model:value="proxyForm.name" placeholder="如: ssh, web" />
        </n-form-item>
        <n-form-item label="代理类型" required>
          <n-select v-model:value="proxyForm.type" :options="proxyTypeOptions" />
        </n-form-item>
        <n-form-item label="本地地址" required>
          <n-input-group>
            <n-select 
              v-model:value="proxyForm.localIP" 
              :options="localIPOptions" 
              style="width: 150px"
              filterable
              tag
            />
            <n-input-number 
              v-model:value="proxyForm.localPort" 
              :min="1" 
              :max="65535"
              placeholder="端口"
              style="flex: 1"
            />
          </n-input-group>
        </n-form-item>
        
        <!-- TCP/UDP 特定 -->
        <n-form-item v-if="['tcp', 'udp'].includes(proxyForm.type)" label="远程端口">
          <n-input-number v-model:value="proxyForm.remotePort" :min="1" :max="65535" style="width: 100%" />
        </n-form-item>

        <!-- HTTP/HTTPS 特定 -->
        <template v-if="['http', 'https'].includes(proxyForm.type)">
          <n-form-item label="自定义域名">
            <n-dynamic-tags v-model:value="proxyForm.customDomains" />
          </n-form-item>
          <n-form-item label="子域名">
            <n-input v-model:value="proxyForm.subDomain" placeholder="如: myapp" />
          </n-form-item>
          <n-form-item label="HTTP认证">
            <n-space>
              <n-input v-model:value="proxyForm.httpUser" placeholder="用户名" />
              <n-input v-model:value="proxyForm.httpPassword" placeholder="密码" type="password" />
            </n-space>
          </n-form-item>
        </template>

        <n-form-item label="加密压缩">
          <n-space>
            <n-checkbox v-model:checked="proxyForm.useEncryption">使用加密</n-checkbox>
            <n-checkbox v-model:checked="proxyForm.useCompression">使用压缩</n-checkbox>
          </n-space>
        </n-form-item>

        <!-- 配置检测 -->
        <n-alert v-if="proxyCheckResult" :type="proxyCheckResult.issues.length > 0 ? 'warning' : 'success'" size="small">
          <template #header>
            配置检测结果
          </template>
          <div v-if="proxyCheckResult.issues.length > 0">
            <div v-for="issue in proxyCheckResult.issues" :key="issue" class="issue-item">
              ⚠️ {{ issue }}
            </div>
          </div>
          <div v-else>
            ✅ 配置检查通过，本地端口有服务在监听
          </div>
          <div v-if="proxyCheckResult.suggestions.length > 0" class="suggestions">
            <div v-for="sugg in proxyCheckResult.suggestions" :key="sugg" class="suggestion-item">
              💡 {{ sugg }}
            </div>
          </div>
        </n-alert>
      </n-form>

      <template #footer>
        <n-space justify="end">
          <n-button @click="showAddProxyModal = false">取消</n-button>
          <n-button @click="checkProxyConfig">检测配置</n-button>
          <n-button type="primary" @click="saveProxy">保存</n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, h, computed, watch } from 'vue'
import { useMessage, type DataTableColumns } from 'naive-ui'
import { configApi, detectorApi } from '@/api/config'
import type { 
  StructuredConfig, 
  ProxySettings, 
  NetworkInfo,
  ProxyCheckResult 
} from '@/types'
import {
  AddOutline,
  SaveOutline,
  RefreshOutline,
  TrashOutline,
  CreateOutline,
  WifiOutline
} from '@vicons/ionicons5'
import { NButton, NIcon, NSpace } from 'naive-ui'

const message = useMessage()

// Tab
const activeTab = ref('visual')

// 配置数据
const defaultConfig: StructuredConfig = {
  server: { addr: '127.0.0.1', port: 7000 },
  auth: { method: 'token', token: '' },
  transport: {
    poolCount: 5,
    tcpMux: true,
    tcpMuxKeepaliveInterval: 30,
    heartbeatInterval: 30,
    heartbeatTimeout: 90,
    tlsEnable: false
  },
  log: { to: 'console', level: 'info', maxDays: 3 },
  webServer: { enable: false },
  proxies: []
}

const config = reactive<StructuredConfig>(JSON.parse(JSON.stringify(defaultConfig)))
const rawConfig = ref('')
const saving = ref(false)
const savingRaw = ref(false)

// 网络信息
const networkInfo = ref<NetworkInfo>({ localIPs: [], hostname: '', recommendIP: '127.0.0.1' })

// 服务器连接检测
const checkingServer = ref(false)
const serverCheckResult = ref<{ reachable: boolean } | null>(null)

// 代理弹窗
const showAddProxyModal = ref(false)
const editingProxy = ref<ProxySettings | null>(null)
const proxyCheckResult = ref<ProxyCheckResult | null>(null)

const proxyForm = reactive<ProxySettings>({
  id: '',
  name: '',
  type: 'tcp',
  localIP: '127.0.0.1',
  localPort: 8080,
  remotePort: 8080,
  useEncryption: false,
  useCompression: false
})

// 选项数据
const proxyTypeOptions = [
  { label: 'TCP', value: 'tcp' },
  { label: 'UDP', value: 'udp' },
  { label: 'HTTP', value: 'http' },
  { label: 'HTTPS', value: 'https' },
  { label: 'STCP', value: 'stcp' }
]

const logOutputOptions = [
  { label: '控制台', value: 'console' },
  { label: '文件', value: 'file' }
]

const logLevelOptions = [
  { label: 'Debug', value: 'debug' },
  { label: 'Info', value: 'info' },
  { label: 'Warn', value: 'warn' },
  { label: 'Error', value: 'error' }
]

const localIPOptions = computed(() => {
  return networkInfo.value.localIPs.map(ip => ({ label: ip, value: ip }))
})

// 代理表格列
const proxyColumns: DataTableColumns<ProxySettings> = [
  { title: '名称', key: 'name', width: 120 },
  { title: '类型', key: 'type', width: 80 },
  { 
    title: '本地地址', 
    key: 'local',
    render(row) {
      return `${row.localIP}:${row.localPort}`
    }
  },
  { 
    title: '远程/域名', 
    key: 'remote',
    render(row) {
      if (['tcp', 'udp'].includes(row.type)) {
        return row.remotePort?.toString() || '-'
      }
      return row.customDomains?.join(', ') || row.subDomain || '-'
    }
  },
  {
    title: '操作',
    key: 'actions',
    width: 120,
    render(row) {
      return h(NSpace, {}, {
        default: () => [
          h(NButton, {
            size: 'small',
            quaternary: true,
            onClick: () => editProxy(row)
          }, { icon: () => h(NIcon, null, { default: () => h(CreateOutline) }) }),
          h(NButton, {
            size: 'small',
            quaternary: true,
            type: 'error',
            onClick: () => deleteProxy(row)
          }, { icon: () => h(NIcon, null, { default: () => h(TrashOutline) }) })
        ]
      })
    }
  }
]

// 加载配置
async function loadConfig() {
  try {
    const res = await configApi.getStructured()
    Object.assign(config, res.data)
    
    const rawRes = await configApi.getRaw()
    rawConfig.value = rawRes.data.content
  } catch (error) {
    message.error('加载配置失败')
  }
}

// 加载网络信息
async function loadNetworkInfo() {
  try {
    const res = await detectorApi.getNetworkInfo()
    networkInfo.value = res.data
    proxyForm.localIP = res.data.recommendIP || '127.0.0.1'
  } catch (error) {
    console.error('获取网络信息失败:', error)
  }
}

// 保存配置
async function saveConfig() {
  saving.value = true
  try {
    await configApi.saveStructured(config)
    message.success('配置保存成功')
    // 刷新原始配置
    const rawRes = await configApi.getRaw()
    rawConfig.value = rawRes.data.content
  } catch (error) {
    message.error('保存配置失败')
  } finally {
    saving.value = false
  }
}

// 保存原始配置
async function saveRawConfig() {
  savingRaw.value = true
  try {
    await configApi.saveRaw(rawConfig.value)
    message.success('配置保存成功')
    // 刷新可视化配置
    const res = await configApi.getStructured()
    Object.assign(config, res.data)
  } catch (error) {
    message.error('保存配置失败')
  } finally {
    savingRaw.value = false
  }
}

// 重置配置
function resetConfig() {
  loadConfig()
  message.info('配置已重置')
}

// 检测服务器连接
async function checkServerConnection() {
  checkingServer.value = true
  try {
    const res = await detectorApi.checkServer(config.server.addr, config.server.port)
    serverCheckResult.value = res.data
    if (res.data.reachable) {
      message.success('服务器连接正常')
    } else {
      message.error('无法连接到服务器: ' + res.data.error)
    }
  } catch (error) {
    message.error('检测失败')
  } finally {
    checkingServer.value = false
  }
}

// 添加/编辑代理
function editProxy(proxy: ProxySettings) {
  editingProxy.value = proxy
  Object.assign(proxyForm, JSON.parse(JSON.stringify(proxy)))
  proxyCheckResult.value = null
  showAddProxyModal.value = true
}

function deleteProxy(proxy: ProxySettings) {
  const index = config.proxies.findIndex(p => p.id === proxy.id)
  if (index > -1) {
    config.proxies.splice(index, 1)
    message.success('代理已删除')
  }
}

function saveProxy() {
  if (!proxyForm.name) {
    message.error('代理名称不能为空')
    return
  }
  if (!proxyForm.localPort) {
    message.error('本地端口不能为空')
    return
  }

  if (editingProxy.value) {
    // 更新
    const index = config.proxies.findIndex(p => p.id === editingProxy.value!.id)
    if (index > -1) {
      config.proxies[index] = JSON.parse(JSON.stringify(proxyForm))
    }
  } else {
    // 新增
    proxyForm.id = Date.now().toString(36)
    config.proxies.push(JSON.parse(JSON.stringify(proxyForm)))
  }

  showAddProxyModal.value = false
  editingProxy.value = null
  message.success('代理保存成功')
}

// 检测代理配置
async function checkProxyConfig() {
  try {
    const res = await detectorApi.checkProxy(proxyForm.localIP, proxyForm.localPort)
    proxyCheckResult.value = res.data
  } catch (error) {
    message.error('检测失败')
  }
}

// 监听弹窗关闭，重置表单
watch(showAddProxyModal, (val) => {
  if (!val) {
    editingProxy.value = null
    proxyCheckResult.value = null
    Object.assign(proxyForm, {
      id: '',
      name: '',
      type: 'tcp',
      localIP: networkInfo.value.recommendIP || '127.0.0.1',
      localPort: 8080,
      remotePort: 8080,
      customDomains: [],
      subDomain: '',
      httpUser: '',
      httpPassword: '',
      useEncryption: false,
      useCompression: false
    })
  }
})

onMounted(() => {
  loadConfig()
  loadNetworkInfo()
})
</script>

<style scoped>
.config-page {
  max-width: 1200px;
  margin: 0 auto;
}

.raw-config-editor {
  font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
  font-size: 14px;
}

.issue-item {
  color: #d03050;
  margin: 4px 0;
}

.suggestion-item {
  color: #2080f0;
  margin: 4px 0;
}

.suggestions {
  margin-top: 8px;
  padding-top: 8px;
  border-top: 1px dashed #e0e0e0;
}
</style>
