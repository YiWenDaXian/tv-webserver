<script setup>
import { ref, computed } from 'vue'
import { Message } from '@arco-design/web-vue'
import { createVideo, uploadVideo } from '@/api/video'
import { useAuthStore } from '@/stores/auth'

const props = defineProps({
  visible: { type: Boolean, default: false }
})
const emit = defineEmits(['update:visible', 'uploaded'])

const auth = useAuthStore()

const videoName = ref('')
const fileItem = ref(null)
const submitting = ref(false)
const percent = ref(0)
const stage = ref('')

const show = computed({
  get: () => props.visible,
  set: (v) => emit('update:visible', v)
})

function onChange(_, files) {
  fileItem.value = files && files.length ? files[0] : null
}

function reset() {
  videoName.value = ''
  fileItem.value = null
  percent.value = 0
  stage.value = ''
}

function close() {
  if (submitting.value) return
  show.value = false
  reset()
}

// 两段式上传（与原 home.js 一致）：
//   ① 先 POST /api/user/:u/videos 建记录，拿到雪花 ID 作为文件名
//   ② 再 POST /stream/upload/:vid-id 把文件传上去
async function submit() {
  const name = videoName.value.trim()
  if (!name) {
    Message.warning('请输入视频名称')
    return
  }
  if (!fileItem.value) {
    Message.warning('请选择视频文件')
    return
  }

  submitting.value = true
  percent.value = 0
  try {
    stage.value = '创建记录…'
    const v = await createVideo(auth.userName, auth.userId, name)
    if (!v || !v.id) {
      Message.error('创建视频记录失败')
      return
    }

    stage.value = '上传文件…'
    await uploadVideo(v.id, fileItem.value.file, (p) => {
      percent.value = p
    })

    Message.success('上传成功')
    show.value = false
    reset()
    emit('uploaded')
  } catch (e) {
    const s = e.response?.status
    if (s === 400) {
      Message.error('文件过大（上限 50MB）')
    } else {
      Message.error('上传失败：' + (s || e.message))
    }
  } finally {
    submitting.value = false
    stage.value = ''
  }
}
</script>

<template>
  <a-modal
    :visible="show"
    title="上传视频"
    :mask-closable="!submitting"
    :closable="!submitting"
    @cancel="close"
    @ok="submit"
    :ok-loading="submitting"
    ok-text="上传"
    cancel-text="取消"
    width="460px"
  >
    <a-form layout="vertical">
      <a-form-item label="视频名称" required>
        <a-input
          v-model="videoName"
          placeholder="给视频起个名字"
          allow-clear
          :disabled="submitting"
        />
      </a-form-item>

      <a-form-item label="视频文件" required>
        <a-upload
          :auto-upload="false"
          :limit="1"
          accept="video/*"
          :disabled="submitting"
          @change="onChange"
        />
        <div class="hint">最大 50MB</div>
      </a-form-item>

      <a-progress
        v-if="submitting"
        :percent="percent"
        :show-text="true"
        size="small"
      />
      <div v-if="stage" class="stage">{{ stage }}</div>
    </a-form>
  </a-modal>
</template>

<style scoped>
.hint {
  font-size: 12px;
  color: #86909c;
  margin-top: 4px;
}

.stage {
  font-size: 12px;
  color: #165dff;
  margin-top: 6px;
}
</style>
