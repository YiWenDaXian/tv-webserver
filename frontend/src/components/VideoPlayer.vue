<script setup>
import { computed } from 'vue'
import { videoUrl } from '@/api/video'

const props = defineProps({
  video: { type: Object, default: null }
})

const src = computed(() => (props.video ? videoUrl(props.video.id) : ''))
</script>

<template>
  <a-card class="player-card" :bordered="false">
    <template v-if="video">
      <video
        :key="video.id"
        class="player"
        :src="src"
        controls
        preload="auto"
      />
      <div class="meta">
        <div class="vname">{{ video.name || '未命名视频' }}</div>
        <div class="vtime">上传于 {{ video.display_ctime }}</div>
      </div>
    </template>

    <a-empty v-else description="还没有视频，点右上角上传一个吧" />
  </a-card>
</template>

<style scoped>
.player-card {
  border-radius: 8px;
}

.player {
  width: 100%;
  max-height: 480px;
  background: #000;
  border-radius: 6px;
  display: block;
}

.meta {
  padding-top: 12px;
}

.vname {
  font-size: 17px;
  font-weight: 500;
  color: #1d2129;
}

.vtime {
  font-size: 12px;
  color: #86909c;
  margin-top: 4px;
}
</style>
