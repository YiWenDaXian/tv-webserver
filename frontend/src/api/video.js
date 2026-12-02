import http from './index'
import axios from 'axios'

// GET /api/user/:username/videos
// 响应: { videos: [ {id, author_id, name, display_ctime}, ... ] }
export function listVideos(userName) {
  return http
    .get(`/user/${encodeURIComponent(userName)}/videos`)
    .then((r) => r.data.videos || [])
}

// POST /api/user/:username/videos
// body: { author_id, name }
// 响应: { id, author_id, name, display_ctime }
export function createVideo(userName, authorId, name) {
  return http
    .post(`/user/${encodeURIComponent(userName)}/videos`, {
      author_id: authorId,
      name
    })
    .then((r) => r.data)
}

// DELETE /api/user/:username/videos/:vid-id
export function deleteVideo(userName, vid) {
  return http
    .delete(`/user/${encodeURIComponent(userName)}/videos/${encodeURIComponent(vid)}`)
    .then((r) => r.data)
}

// POST /stream/upload/:vid-id  （multipart，字段名 file）
// 用独立实例：不套 /api 前缀，也不做 15s 超时（大文件要久一点）
const uploader = axios.create({ baseURL: '/stream', timeout: 0 })

export function uploadVideo(vid, file, onProgress) {
  const fd = new FormData()
  fd.append('file', file)
  return uploader
    .post(`/upload/${encodeURIComponent(vid)}`, fd, {
      headers: { 'Content-Type': 'multipart/form-data' },
      onUploadProgress: (e) => {
        if (onProgress && e.total) {
          onProgress(Math.round((e.loaded / e.total) * 100))
        }
      }
    })
    .then((r) => r.data)
}

// 播放地址：走 /stream 前缀，由 Nginx（或 Vite 代理）转发到 streamserver
export function videoUrl(vid) {
  return `/stream/videos/${encodeURIComponent(vid)}`
}
