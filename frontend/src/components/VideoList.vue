<script setup>
import { videoUrl } from '@/api/video'

const props = defineProps({
  videos: { type: Array, default: () => [] },
  currentId: { type: String, default: '' },
  disabled: { type: Boolean, default: false }
})

const emit = defineEmits(['select', 'delete'])
</script>

<template>
  <a-card class="list-card" :bordered="false" title="我的视频">
    <template #extra>
      <a-tag>{{ videos.length }} 个</a-tag>
    </template>

    <a-empty v-if="!videos.length" description="暂无视频" />

    <div
      v-for="v in videos"
      :key="v.id"
      class="video-item"
      :class="{ active: v.id === currentId }"
      @click="emit('select', v)"
    >
      <div class="thumb">
        <video :src="videoUrl(v.id)" preload="metadata" muted />
      </div>

      <div class="info">
        <div class="title">{{ v.name || '未命名视频' }}</div>
        <div class="time">{{ v.display_ctime }}</div>
      </div>

      <a-button
        size="mini"
        status="danger"
        :disabled="disabled"
        @click.stop="emit('delete', v)"
      >
        删除
      </a-button>
    </div>
  </a-card>
</template>

<style scoped>
.list-card {
  border-radius: 8px;
}

.video-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px;
  border-radius: 6px;
  cursor: pointer;
  border: 1px solid transparent;
  transition: all 0.15s;
}

.video-item:hover {
  background: #f7f8fa;
}

.video-item.active {
  background: #e8f3ff;
  border-color: #165dff;
}

.thumb {
  flex: 0 0 96px;
  height: 60px;
  background: #000;
  border-radius: 4px;
  overflow: hidden;
}

.thumb video {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.info {
  flex: 1;
  min-width: 0;
}

.title {
  font-size: 14px;
  color: #1d2129;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.time {
  font-size: 12px;
  color: #86909c;
  margin-top: 2px;
}
</style>
