<template>
  <div class="logs-page">
    <n-card title="运行日志">
      <template #header-extra>
        <n-space>
          <n-tag :type="wsConnected ? 'success' : 'error'" size="small">
            {{ wsConnected ? '实时' : '离线' }}
          </n-tag>
          <n-button size="small" @click="handleClear">
            <template #icon>
              <n-icon><trash-outline /></n-icon>
            </template>
            清空
          </n-button>
          <n-button size="small" @click="handleRefresh">
            <template #icon>
              <n-icon><refresh-outline /></n-icon>
            </template>
            刷新
          </n-button>
        </n-space>
      </template>

      <n-space vertical>
        <n-space>
          <n-select
            v-model:value="filterLevel"
            :options="levelOptions"
            placeholder="日志级别"
            clearable
            style="width: 120px;"
          />
          <n-input
            v-model:value="searchKeyword"
            placeholder="搜索日志内容..."
            clearable
            style="width: 300px;"
          >
            <template #prefix>
              <n-icon><search-outline /></n-icon>
            </template>
          </n-input>
          <n-button @click="exportLogs">
            <template #icon>
              <n-icon><download-outline /></n-icon>
            </template>
            导出
          </n-button>
        </n-space>

        <div class="log-container" ref="logContainer">
          <div
            v-for="log in filteredLogs"
            :key="log.id"
            class="log-line"
            :class="`log-${log.level}`"
          >
            <span class="log-time">{{ formatTime(log.timestamp) }}</span>
            <span class="log-level">[{{ log.level.toUpperCase() }}]</span>
            <span class="log-source">[{{ log.source }}]</span>
            <span class="log-message">{{ log.message }}</span>
          </div>
          <div v-if="filteredLogs.length === 0" class="log-empty">
            暂无日志
          </div>
        </div>

        <n-pagination
          v-model:page="currentPage"
          :page-count="pageCount"
          :page-size="pageSize"
          show-size-picker
          :page-sizes="[50, 100, 200, 500]"
          @update:page="handlePageChange"
          @update:page-size="handlePageSizeChange"
        />
      </n-space>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick } from 'vue'
import { storeToRefs } from 'pinia'
import { useAppStore } from '@/stores/app'
import { format } from 'date-fns'
import type { LogEntry } from '@/types'
import {
  TrashOutline,
  RefreshOutline,
  SearchOutline,
  DownloadOutline
} from '@vicons/ionicons5'

const appStore = useAppStore()
const { logs, wsConnected } = storeToRefs(appStore)

const logContainer = ref<HTMLElement>()
const filterLevel = ref<string | null>(null)
const searchKeyword = ref('')
const currentPage = ref(1)
const pageSize = ref(100)
const autoScroll = ref(true)

const levelOptions = [
  { label: 'DEBUG', value: 'debug' },
  { label: 'INFO', value: 'info' },
  { label: 'WARN', value: 'warn' },
  { label: 'ERROR', value: 'error' }
]

const filteredLogs = computed(() => {
  let result = [...logs.value]
  
  // 级别过滤
  if (filterLevel.value) {
    result = result.filter(log => log.level === filterLevel.value)
  }
  
  // 关键字搜索
  if (searchKeyword.value) {
    const keyword = searchKeyword.value.toLowerCase()
    result = result.filter(log => 
      log.message.toLowerCase().includes(keyword)
    )
  }
  
  return result
})

const pageCount = computed(() => {
  return Math.ceil(filteredLogs.value.length / pageSize.value) || 1
})

function formatTime(timestamp: string) {
  return format(new Date(timestamp), 'yyyy-MM-dd HH:mm:ss.SSS')
}

function handleClear() {
  appStore.clearLogs()
}

function handleRefresh() {
  // 触发重新连接 WebSocket
  window.location.reload()
}

function handlePageChange(page: number) {
  currentPage.value = page
}

function handlePageSizeChange(size: number) {
  pageSize.value = size
  currentPage.value = 1
}

function exportLogs() {
  const content = logs.value.map(log => 
    `${formatTime(log.timestamp)} [${log.level.toUpperCase()}] [${log.source}] ${log.message}`
  ).join('\n')
  
  const blob = new Blob([content], { type: 'text/plain' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `frp-logs-${format(new Date(), 'yyyyMMdd-HHmmss')}.txt`
  a.click()
  URL.revokeObjectURL(url)
}

// 自动滚动
watch(() => logs.value.length, () => {
  if (autoScroll.value) {
    nextTick(() => {
      if (logContainer.value) {
        logContainer.value.scrollTop = logContainer.value.scrollHeight
      }
    })
  }
})
</script>

<style scoped>
.logs-page {
  height: 100%;
}

.log-container {
  height: calc(100vh - 300px);
  min-height: 400px;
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
  padding: 2px 0;
  border-bottom: 1px solid #2d2d2d;
}

.log-time {
  color: #858585;
  flex-shrink: 0;
  min-width: 160px;
}

.log-level {
  flex-shrink: 0;
  min-width: 50px;
  font-weight: bold;
}

.log-source {
  flex-shrink: 0;
  min-width: 60px;
  color: #858585;
}

.log-message {
  word-break: break-all;
  flex: 1;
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

.log-empty {
  color: #858585;
  text-align: center;
  padding-top: 100px;
}
</style>
