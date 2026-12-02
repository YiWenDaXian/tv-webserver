<script setup>
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { useAuthStore } from '@/stores/auth'

const emit = defineEmits(['upload'])

const router = useRouter()
const auth = useAuthStore()

function onLogout() {
  auth.logout()
  Message.success('已退出登录')
  router.push('/')
}
</script>

<template>
  <a-layout-header class="app-header">
    <div class="left">
      <span class="logo">MovieDash</span>
      <a-divider direction="vertical" />
      <span class="uname">
        <icon-user /> {{ auth.userName }}
      </span>
    </div>

    <a-space>
      <a-button type="primary" @click="emit('upload')">
        <template #icon><icon-upload /></template>
        上传视频
      </a-button>
      <a-button status="danger" @click="onLogout">
        <template #icon><icon-export /></template>
        退出
      </a-button>
    </a-space>
  </a-layout-header>
</template>

<style scoped>
.app-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #fff;
  border-bottom: 1px solid #e5e6eb;
  padding: 0 24px;
  height: 62px;
}

.left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.logo {
  font-size: 20px;
  font-weight: 600;
  color: #165dff;
}

.uname {
  color: #4e5969;
  font-size: 14px;
}
</style>
