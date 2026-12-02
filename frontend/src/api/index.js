import axios from 'axios'
import { Message } from '@arco-design/web-vue'
import { getCookie, clearAuthCookies } from '@/utils/cookie'

// 所有业务接口都以 /api 为前缀（Go 端已有该前缀，这里直接拼上即可）。
const http = axios.create({
  baseURL: '/api',
  timeout: 15000
})

// 请求拦截：统一注入会话头。
// 对比旧代码 home.js 里每个请求都手写 headers: {'X-Session-Id': session}，
// 这里一次搞定。
http.interceptors.request.use((cfg) => {
  const sid = getCookie('session')
  if (sid) {
    cfg.headers['X-Session-Id'] = sid
  }
  return cfg
})

// 响应拦截：401 统一跳回登录页
http.interceptors.response.use(
  (r) => r,
  (err) => {
    const status = err.response?.status
    if (status === 401) {
      clearAuthCookies()
      Message.error('登录已过期，请重新登录')
      if (window.location.pathname !== '/') {
        window.location.href = '/'
      }
    } else if (status && status >= 500) {
      Message.error(`服务端错误 ${status}`)
    } else if (!err.response) {
      Message.error('网络异常，请检查后端服务是否启动')
    }
    return Promise.reject(err)
  }
)

export default http
