<template>
  <div class="dashboard">
    <n-grid :cols="4" :x-gap="16" :y-gap="16">
      <!-- 状态卡片 -->
      <n-grid-item>
        <n-card>
          <n-statistic label="运行状态">
            <template #prefix>
              <n-icon :color="statusColor" size="24">
                <checkmark-circle v-if="isRunning" />
                <close-circle v-else-if="isError" />
                <ellipse v-else />
              </n-icon>
            </template>
            <n-tag :type="statusType" size="large">
              {{ statusText }}
            </n-tag>
          </n-statistic>
        </n-card>
      </n-grid-item>

      <n-grid-item>
        <n-card>
          <n-statistic label="进程 PID" :value="status?.pid || '-'" />
        </n-card>
      </n-grid-item>

      <n-grid-item>
        <n-card>
          <n-statistic label="运行时间" :value="uptimeText" />
        </n-card>
      </n-grid-item>

      <n-grid-item>
        <n-card>
          <n-statistic label="重启次数" :value="status?.restartCount || 0" />
        </n-card>
      </n-grid-item>
    </n-grid>

    <!-- 控制按钮 -->
    <n-card title="服务控制" class="control-card">
      <n-space>
        <n-button
          type="success"
          size="large"
          :loading="starting"
          :disabled="isRunning"
          @click="handleStart"
        >
          <template #icon>
            <n-icon><play-outline /></n-icon>
          </template>
          启动
        </n-button>

        <n-button
          type="error"
          size="large"
          :loading="stopping"
          :disabled="!isRunning"
          @click="handleStop"
        >
          <template #icon>
            <n-icon><stop-outline /></n-icon>
          </template>
          停止
        </n-button>

        <n-button
          type="warning"
          size="large"
          :loading="restarting"
          :disabled="!isRunning"
          @click="handleRestart"
        >
          <template #icon>
            <n-icon><refresh-outline /></n-icon>
          </template>
          重启
        </n-button>
      </n-space>
    </n-card>

    <!-- 实时日志预览 -->
    <n-card title="实时日志" class="log-card">
      <template #header-extra>
        <n-button text size="small" @click="$router.push('/logs')">
          查看全部
          <n-icon><chevron-forward-outline /></n-icon>
        </n-button>
      </template>
      
      <div class="log-preview" ref="logContainer">
        <div
          v-for="(log, index) in recentLogs"
          :key="log.id"
          class="log-line"
          :class="`log-${log.level}`"
        >
          <span class="log-time">{{ formatTime(log.timestamp) }}</span>
          <span class="log-level">[{{ log.level.toUpperCase() }}]</span>
          <span class="log-message">{{ log.message }}</span>
        </div>
        <div v-if="recentLogs.length === 0" class="log-empty">
          暂无日志...
        </div>
      </div>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch, nextTick } from 'vue'
import { storeToRefs } from 'pinia'
import { useMessage } from 'naive-ui'
import { useAppStore } from '@/stores/app'
import { wsClient } from '@/utils/websocket'
import { format } from 'date-fns'
import {
  CheckmarkCircle,
  CloseCircle,
  Ellipse,
  PlayOutline,
  StopOutline,
  RefreshOutline,
  ChevronForwardOutline
} from '@vicons/ionicons5'

const message = useMessage()
const appStore = useAppStore()
const { status, logs, isRunning, isError } = storeToRefs(appStore)

const starting = ref(false)
const stopping = ref(false)
const restarting = ref(false)
const logContainer = ref<HTMLElement>()

const statusText = computed(() => {
  const map: Record<string, string> = {
    'running': '运行中',
    'stopped': '已停止',
    'starting': '启动中',
    'stopping': '停止中',
    'error': '异常'
  }
  return map[status.value?.status || 'stopped'] || '未知'
})

const statusType = computed(() => {
  const map: Record<string, 'success' | 'error' | 'default' | 'warning'> = {
    'running': 'success',
    'stopped': 'default',
    'starting': 'warning',
    'stopping': 'warning',
    'error': 'error'
  }
  return map[status.value?.status || 'stopped'] || 'default'
})

const statusColor = computed(() => {
  const map: Record<string, string> = {
    'running': '#18a058',
    'stopped': '#8c8c8c',
    'starting': '#f0a020',
    'stopping': '#f0a020',
    'error': '#d03050'
  }
  return map[status.value?.status || 'stopped'] || '#8c8c8c'
})

const uptimeText = computed(() => {
  if (!status.value?.startTime || !isRunning.value) {
    return '-'
  }
  const start = new Date(status.value.startTime)
  const now = new Date()
  const diff = Math.floor((now.getTime() - start.getTime()) / 1000)
  
  const hours = Math.floor(diff / 3600)
  const minutes = Math.floor((diff % 3600) / 60)
  const seconds = diff % 60
  
  if (hours > 0) {
    return `${hours}小时 ${minutes}分`
  }
  if (minutes > 0) {
    return `${minutes}分 ${seconds}秒`
  }
  return `${seconds}秒`
})

const recentLogs = computed(() => {
  return logs.value.slice(-20)
})

async function handleStart() {
  starting.value = true
  try {
    await appStore.start()
    message.success('FRPC 启动成功')
  } catch (error) {
    message.error('启动失败')
  } finally {
    starting.value = false
  }
}

async function handleStop() {
  stopping.value = true
  try {
    await appStore.stop()
    message.success('FRPC 已停止')
  } catch (error) {
    message.error('停止失败')
  } finally {
    stopping.value = false
  }
}

async function handleRestart() {
  restarting.value = true
  try {
    await appStore.restart()
    message.success('FRPC 重启成功')
  } catch (error) {
    message.error('重启失败')
  } finally {
    restarting.value = false
  }
}

function formatTime(timestamp: string) {
  return format(new Date(timestamp), 'HH:mm:ss')
}

function scrollToBottom() {
  nextTick(() => {
    if (logContainer.value) {
      logContainer.value.scrollTop = logContainer.value.scrollHeight
    }
  })
}

// 自动滚动
watch(() => logs.value.length, scrollToBottom)

let statusTimer: ReturnType<typeof setInterval>

onMounted(() => {
  appStore.fetchStatus()
  wsClient.connect()
  
  // 定时刷新状态
  statusTimer = setInterval(() => {
    appStore.fetchStatus()
  }, 5000)
})

onUnmounted(() => {
  clearInterval(statusTimer)
})
</script>

<style scoped>
.dashboard {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.control-card {
  margin-top: 8px;
}

.log-card {
  margin-top: 8px;
}

.log-preview {
  height: 300px;
  overflow-y: auto;
  background: #1e1e1e;
  border-radius: 4px;
  padding: 12px;
  font-family: 'Consolas', 'Monaco', monospace;
  font-size: 13px;
  line-height: 1.6;
}

.log-line {
  display: flex;
  gap: 12px;
  color: #d4d4d4;
}

.log-time {
  color: #858585;
  flex-shrink: 0;
}

.log-level {
  flex-shrink: 0;
  font-weight: bold;
}

.log-info .log-level {
  color: #4ec9b0;
}

.log-warn .log-level {
  color: #dcdcaa;
}

.log-error .log-level {
  color: #f48771;
}

.log-debug .log-level {
  color: #9cdcfe;
}

.log-message {
  word-break: break-all;
}

.log-empty {
  color: #858585;
  text-align: center;
  padding-top: 100px;
}
</style>
