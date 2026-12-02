<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Modal, Message } from '@arco-design/web-vue'
import AppHeader from '@/components/AppHeader.vue'
import VideoPlayer from '@/components/VideoPlayer.vue'
import VideoList from '@/components/VideoList.vue'
import CommentList from '@/components/CommentList.vue'
import UploadModal from '@/components/UploadModal.vue'

import { useAuthStore } from '@/stores/auth'
import { listVideos, deleteVideo as apiDeleteVideo } from '@/api/video'

const router = useRouter()
const auth = useAuthStore()

const videos = ref([])
const current = ref(null)
const loading = ref(false)
const deleting = ref(false)
const uploadVisible = ref(false)

const currentId = computed(() => current.value?.id || '')

async function loadVideos() {
  loading.value = true
  try {
    // 后端已保证空列表返回 []，这里再兜一层 || [] 防 null
    videos.value = (await listVideos(auth.userName)) || []

    if (!current.value && videos.value.length) {
      current.value = videos.value[0]
    } else if (current.value) {
      // 刷新后保持选中，若已被删除则回退到第一个
      const still = videos.value.find((v) => v.id === current.value.id)
      current.value = still || videos.value[0] || null
    }
  } catch (e) {
    videos.value = []
    if (e.response?.status === 401) {
      router.push('/')
    }
  } finally {
    loading.value = false
  }
}

function selectVideo(v) {
  current.value = v
}

function confirmDelete(v) {
  Modal.warning({
    title: '确认删除',
    content: `确定删除视频「${v.name || v.id}」吗？此操作不可恢复。`,
    hideCancel: false,
    okText: '删除',
    cancelText: '取消',
    onOk: async () => {
      deleting.value = true
      try {
        await apiDeleteVideo(auth.userName, v.id)
        Message.success('已删除')
        if (current.value?.id === v.id) {
          current.value = null
        }
        await loadVideos()
      } catch (e) {
        Message.error('删除失败：' + (e.response?.status || e.message))
      } finally {
        deleting.value = false
      }
    }
  })
}

onMounted(loadVideos)
</script>

<template>
  <a-layout class="page">
    <AppHeader @upload="uploadVisible = true" />

    <a-layout-content class="content">
      <a-spin :loading="loading" style="width: 100%">
        <div class="grid">
          <div class="left">
            <VideoPlayer :video="current" />
            <CommentList :video-id="currentId" />
          </div>

          <div class="right">
            <VideoList
              :videos="videos"
              :current-id="currentId"
              :disabled="deleting"
              @select="selectVideo"
              @delete="confirmDelete"
            />
          </div>
        </div>
      </a-spin>
    </a-layout-content>

    <UploadModal v-model:visible="uploadVisible" @uploaded="loadVideos" />
  </a-layout>
</template>

<style scoped>
.page {
  min-height: 100vh;
}

.content {
  padding: 20px 24px;
}

.grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 380px;
  gap: 20px;
  align-items: start;
}

.left {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
}

@media (max-width: 1024px) {
  .grid {
    grid-template-columns: 1fr;
  }
}
</style>
