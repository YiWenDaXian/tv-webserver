<script setup>
import { onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()

// 刷新页面后恢复 user_id
onMounted(() => {
  auth.restore()
})
</script>

<template>
  <router-view />
</template>
