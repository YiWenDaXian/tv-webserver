import http from './index'

// GET /api/videos/:vid-id/comments
// 响应: { comments: [ {id, video_id, author, content}, ... ] }
export function listComments(vid) {
  return http
    .get(`/videos/${encodeURIComponent(vid)}/comments`)
    .then((r) => r.data.comments || [])
}

// POST /api/videos/:vid-id/comments
// body: { author_id, content }
export function postComment(vid, authorId, content) {
  return http
    .post(`/videos/${encodeURIComponent(vid)}/comments`, {
      author_id: authorId,
      content
    })
    .then((r) => r.data)
}
