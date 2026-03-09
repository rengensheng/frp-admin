<template>
  <n-layout has-sider class="layout">
    <n-layout-sider
      bordered
      collapse-mode="width"
      :collapsed-width="64"
      :width="240"
      :collapsed="collapsed"
      show-trigger
      @collapse="collapsed = true"
      @expand="collapsed = false"
    >
      <div class="logo">
        <n-icon size="28" color="#1890ff">
          <cloud-outline />
        </n-icon>
        <span v-if="!collapsed" class="logo-text">FRP Admin</span>
      </div>
      
      <n-menu
        :collapsed="collapsed"
        :collapsed-width="64"
        :collapsed-icon-size="22"
        :options="menuOptions"
        :value="activeKey"
        @update:value="handleMenuSelect"
      />
    </n-layout-sider>

    <n-layout>
      <n-layout-header bordered class="header">
        <div class="header-left">
          <span class="page-title">{{ pageTitle }}</span>
        </div>
        <div class="header-right">
          <n-tooltip placement="bottom">
            <template #trigger>
              <n-tag :type="connectionStatusType" size="small">
                <template #icon>
                  <n-icon>
                    <wifi-outline v-if="wsConnected" />
                    <wifi-off-outline v-else />
                  </n-icon>
                </template>
                {{ wsConnected ? '已连接' : '未连接' }}
              </n-tag>
            </template>
            WebSocket 状态
          </n-tooltip>
          
          <n-button quaternary circle @click="toggleTheme">
            <template #icon>
              <n-icon>
                <sunny-outline v-if="isDark" />
                <moon-outline v-else />
              </n-icon>
            </template>
          </n-button>
        </div>
      </n-layout-header>

      <n-layout-content class="content">
        <router-view />
      </n-layout-content>
    </n-layout>
  </n-layout>
</template>

<script setup lang="ts">
import { ref, computed, h, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { storeToRefs } from 'pinia'
import { useAppStore } from '@/stores/app'
import type { MenuOption } from 'naive-ui'
import {
  CloudOutline,
  SpeedometerOutline,
  SettingsOutline,
  DocumentTextOutline,
  WifiOutline,
  SunnyOutline,
  MoonOutline
} from '@vicons/ionicons5'

const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const { isDark, wsConnected } = storeToRefs(appStore)

const collapsed = ref(false)
const activeKey = computed(() => route.name as string)
const pageTitle = computed(() => route.meta.title as string || '')

const connectionStatusType = computed(() => {
  return wsConnected.value ? 'success' : 'error'
})

const menuOptions: MenuOption[] = [
  {
    label: '概览',
    key: 'Dashboard',
    icon: () => h(SpeedometerOutline, null, { default: () => h(SpeedometerOutline) })
  },
  {
    label: '配置管理',
    key: 'Config',
    icon: () => h(SettingsOutline, null, { default: () => h(SettingsOutline) })
  },
  {
    label: '日志查看',
    key: 'Logs',
    icon: () => h(DocumentTextOutline, null, { default: () => h(DocumentTextOutline) })
  }
]

function handleMenuSelect(key: string) {
  router.push({ name: key })
}

function toggleTheme() {
  appStore.toggleTheme()
}
</script>

<style scoped>
.layout {
  height: 100vh;
}

.logo {
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  border-bottom: 1px solid var(--border-color);
}

.logo-text {
  font-size: 18px;
  font-weight: 600;
  color: var(--text-color);
}

.header {
  height: 64px;
  padding: 0 24px;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.page-title {
  font-size: 18px;
  font-weight: 600;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 16px;
}

.content {
  padding: 24px;
  background: var(--body-color);
  overflow: auto;
}
</style>
