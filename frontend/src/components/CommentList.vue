<script setup>
import { ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import { listComments, postComment } from '@/api/comment'
import { useAuthStore } from '@/stores/auth'

const props = defineProps({
  videoId: { type: String, default: '' }
})

const auth = useAuthStore()
const comments = ref([])
const content = ref('')
const loading = ref(false)
const posting = ref(false)

async function refresh(vid) {
  if (!vid) {
    comments.value = []
    return
  }
  loading.value = true
  try {
    comments.value = await listComments(vid)
  } catch (e) {
    comments.value = []
  } finally {
    loading.value = false
  }
}

watch(
  () => props.videoId,
  (vid) => refresh(vid),
  { immediate: true }
)

async function submit() {
  const text = content.value.trim()
  if (!text) {
    Message.warning('评论内容不能为空')
    return
  }
  if (!props.videoId) return

  posting.value = true
  try {
    await postComment(props.videoId, auth.userId, text)
    content.value = ''
    Message.success('评论成功')
    await refresh(props.videoId)
  } catch (e) {
    Message.error('发表失败')
  } finally {
    posting.value = false
  }
}
</script>

<template>
  <a-card class="comment-card" :bordered="false">
    <template #title>
      评论 <span class="count">({{ comments.length }})</span>
    </template>

    <a-textarea
      v-model="content"
      placeholder="写下你的评论…"
      :auto-size="{ minRows: 2, maxRows: 5 }"
      :disabled="!videoId"
    />
    <div class="actions">
      <a-button
        type="primary"
        :loading="posting"
        :disabled="!videoId"
        @click="submit"
      >
        发表评论
      </a-button>
    </div>

    <a-divider :margin="12" />

    <a-spin :loading="loading" style="width: 100%">
      <a-empty v-if="!comments.length" description="还没有评论" />

      <div v-for="c in comments" :key="c.id" class="comment">
        <div class="author">{{ c.author }} 说：</div>
        <div class="content">{{ c.content }}</div>
      </div>
    </a-spin>
  </a-card>
</template>

<style scoped>
.comment-card {
  border-radius: 8px;
}

.count {
  color: #86909c;
  font-weight: normal;
}

.actions {
  margin-top: 10px;
  text-align: right;
}

.comment {
  padding: 10px 0;
  border-bottom: 1px solid #f2f3f5;
}

.comment:last-child {
  border-bottom: none;
}

.author {
  font-size: 12px;
  color: #86909c;
  margin-bottom: 4px;
}

.content {
  font-size: 14px;
  color: #1d2129;
  line-height: 1.6;
  word-break: break-word;
}
</style>
