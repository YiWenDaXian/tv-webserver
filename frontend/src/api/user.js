import http from './index'

// POST /api/user  注册
// 响应: { success: true, session_id: "..." }
export function register(userName, pwd) {
  return http.post('/user', { user_name: userName, pwd }).then((r) => r.data)
}

// POST /api/user/:username  登录
// 响应: { success: true, session_id: "..." }
export function login(userName, pwd) {
  return http
    .post(`/user/${encodeURIComponent(userName)}`, { user_name: userName, pwd })
    .then((r) => r.data)
}

// GET /api/user/:username  取用户信息（需要 X-Session-Id）
// 响应: { id: 1 }
export function getUserInfo(userName) {
  return http.get(`/user/${encodeURIComponent(userName)}`).then((r) => r.data)
}
