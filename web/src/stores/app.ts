import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { FRPCStatus, LogEntry } from '@/types'
import { frpcApi } from '@/api/frpc'

export const useAppStore = defineStore('app', () => {
  // State
  const status = ref<FRPCStatus | null>(null)
  const logs = ref<LogEntry[]>([])
  const isDark = ref(false)
  const wsConnected = ref(false)

  // Getters
  const isRunning = computed(() => status.value?.status === 'running')
  const isStopped = computed(() => status.value?.status === 'stopped')
  const isError = computed(() => status.value?.status === 'error')

  // Actions
  async function fetchStatus() {
    try {
      const res = await frpcApi.getStatus()
      status.value = res.data
      return res.data
    } catch (error) {
      console.error('获取状态失败:', error)
      throw error
    }
  }

  async function start() {
    const res = await frpcApi.start()
    await fetchStatus()
    return res
  }

  async function stop(force = false) {
    const res = await frpcApi.stop(force)
    await fetchStatus()
    return res
  }

  async function restart() {
    const res = await frpcApi.restart()
    await fetchStatus()
    return res
  }

  function addLog(log: LogEntry) {
    logs.value.push(log)
    if (logs.value.length > 1000) {
      logs.value = logs.value.slice(-1000)
    }
  }

  function clearLogs() {
    logs.value = []
  }

  function toggleTheme() {
    isDark.value = !isDark.value
  }

  function setWsConnected(connected: boolean) {
    wsConnected.value = connected
  }

  return {
    status,
    logs,
    isDark,
    wsConnected,
    isRunning,
    isStopped,
    isError,
    fetchStatus,
    start,
    stop,
    restart,
    addLog,
    clearLogs,
    toggleTheme,
    setWsConnected
  }
})
