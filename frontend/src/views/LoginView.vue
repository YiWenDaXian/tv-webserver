<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { register as apiRegister, login as apiLogin } from '@/api/user'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const auth = useAuthStore()

const mode = ref('login') // login | register
const loading = ref(false)

const form = reactive({
  username: '',
  pwd: ''
})

function resetForm() {
  form.username = ''
  form.pwd = ''
}

async function submit() {
  const uname = form.username.trim()
  const pwd = form.pwd

  if (!uname || !pwd) {
    Message.warning('请填写用户名和密码')
    return
  }

  loading.value = true
  try {
    const fn = mode.value === 'login' ? apiLogin : apiRegister
    const res = await fn(uname, pwd)

    if (!res || !res.session_id) {
      Message.error('服务端未返回 session_id')
      return
    }

    await auth.applyLogin(uname, res.session_id)
    Message.success(mode.value === 'login' ? '登录成功' : '注册成功')
    resetForm()
    router.push('/userhome')
  } catch (e) {
    const status = e.response?.status
    if (status === 401) {
      Message.error('用户名或密码错误')
    } else if (status === 500) {
      Message.error('注册失败，用户名可能已存在')
    } else {
      Message.error('操作失败：' + (e.response?.status || e.message))
    }
  } finally {
    loading.value = false
  }
}

function switchMode(m) {
  mode.value = m
  resetForm()
}
</script>

<template>
  <div class="login-page">
    <a-card class="login-card" :bordered="false">
      <div class="brand">
        <h1>MovieDash</h1>
        <p>上传、管理、观看你的视频</p>
      </div>

      <a-tabs v-model:active-key="mode" @change="switchMode" destroy-on-hide="false">
        <a-tab-pane key="login" title="登录" />
        <a-tab-pane key="register" title="注册" />
      </a-tabs>

      <a-form layout="vertical" @submit="submit">
        <a-form-item label="用户名">
          <a-input
            v-model="form.username"
            placeholder="请输入用户名"
            allow-clear
            size="large"
          >
            <template #prefix><icon-user /></template>
          </a-input>
        </a-form-item>

        <a-form-item label="密码">
          <a-input-password
            v-model="form.pwd"
            placeholder="请输入密码"
            allow-clear
            size="large"
          >
            <template #prefix><icon-lock /></template>
          </a-input-password>
        </a-form-item>

        <a-button
          type="primary"
          html-type="submit"
          long
          size="large"
          :loading="loading"
          @click="submit"
        >
          {{ mode === 'login' ? '登录' : '注册' }}
        </a-button>
      </a-form>
    </a-card>
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #165dff 0%, #722ed1 100%);
  padding: 24px;
}

.login-card {
  width: 100%;
  max-width: 400px;
  border-radius: 12px;
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.2);
}

.brand {
  text-align: center;
  margin-bottom: 8px;
}

.brand h1 {
  margin: 0 0 6px;
  font-size: 30px;
  color: #165dff;
}

.brand p {
  margin: 0 0 8px;
  color: #86909c;
  font-size: 13px;
}
</style>
