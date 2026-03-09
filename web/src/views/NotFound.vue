<template>
  <n-result
    status="404"
    title="404 页面不存在"
    description="您访问的页面不存在或已被移除"
  >
    <template #footer>
      <n-button @click="$router.push('/')">
        返回首页
      </n-button>
    </template>
  </n-result>
</template>

<script setup lang="ts">
// 404 页面
</script>

<style scoped>
.n-result {
  padding-top: 100px;
}
</style>
