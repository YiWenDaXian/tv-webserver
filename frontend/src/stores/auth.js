import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { getCookie, setCookie, clearAuthCookies } from '@/utils/cookie'
import { getUserInfo } from '@/api/user'

export const useAuthStore = defineStore('auth', () => {
  const userName = ref(getCookie('username'))
  const sessionId = ref(getCookie('session'))
  const userId = ref(0)

  const loggedIn = computed(() => !!userName.value && !!sessionId.value)

  // 登录/注册成功后写入：cookie 沿用旧逻辑，user_id 通过接口拿
  async function applyLogin(uname, sid) {
    userName.value = uname
    sessionId.value = sid
    setCookie('session', sid, 30)
    setCookie('username', uname, 30)

    try {
      const info = await getUserInfo(uname)
      userId.value = info.id || 0
    } catch (e) {
      userId.value = 0
      throw e
    }
  }

  // 页面刷新后从已有 session 恢复 userId
  async function restore() {
    if (!loggedIn.value) return
    try {
      const info = await getUserInfo(userName.value)
      userId.value = info.id || 0
    } catch (e) {
      userId.value = 0
    }
  }

  function logout() {
    clearAuthCookies()
    userName.value = ''
    sessionId.value = ''
    userId.value = 0
  }

  return { userName, sessionId, userId, loggedIn, applyLogin, restore, logout }
})
