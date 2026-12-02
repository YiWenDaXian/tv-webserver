// 保留原 home.js 的 cookie 读写语义：
// session 与 username 都是 path=/，前者有效期 30 分钟。

const DEFAULT_COOKIE_EXPIRE_TIME = 30 // 分钟

export function setCookie(cname, cvalue, exmin = DEFAULT_COOKIE_EXPIRE_TIME) {
  const d = new Date()
  d.setTime(d.getTime() + exmin * 60 * 1000)
  document.cookie = `${cname}=${cvalue};expires=${d.toUTCString()};path=/`
}

export function getCookie(cname) {
  const name = `${cname}=`
  const ca = document.cookie.split(';')
  for (let i = 0; i < ca.length; i++) {
    let c = ca[i]
    while (c.charAt(0) === ' ') {
      c = c.substring(1)
    }
    if (c.indexOf(name) === 0) {
      return c.substring(name.length, c.length)
    }
  }
  return ''
}

export function removeCookie(cname) {
  document.cookie = `${cname}=;expires=Thu, 01 Jan 1970 00:00:00 GMT;path=/`
}

export function clearAuthCookies() {
  removeCookie('session')
  removeCookie('username')
}

export function isLoggedIn() {
  return !!getCookie('username') && !!getCookie('session')
}
