package handler

import (
	"net/http"
	"webserver/api/defs"

	"github.com/julienschmidt/httprouter"
)

type middleWareHandler struct {
	r *httprouter.Router
}

// NewMiddleWareHandler 包装路由，预留会话校验中间件的位置
func NewMiddleWareHandler(r *httprouter.Router) http.Handler {
	m := middleWareHandler{}
	m.r = r
	return m
}

func (m middleWareHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.r.ServeHTTP(w, r)
}

// auth 包装需要登录的路由：先校验 X-Session-Id，合法则把用户名写入
// X-User-Name 请求头，供 handler 里的 ValidateUser 使用；不合法直接 401。
//
// 注册（POST /user）和登录（POST /user/:username）不套这一层。
func auth(h httprouter.Handle) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		if !validateUserSession(r) {
			sendErrorResponse(w, defs.ErrorNotAuthUser)
			return
		}
		h(w, r, p)
	}
}

// apiPrefix 是 api server 的统一路由前缀。
// 加上它之后，Nginx 只需按 location /api/ 原样透传（proxy_pass 不带尾斜杠），
// 浏览器、Nginx 日志、后端日志三者的路径完全一致，排查问题不必再换算。
const apiPrefix = "/api"

// RegisterHandler 注册 api server 的路由
func RegisterHandler() *httprouter.Router {
	router := httprouter.New()

	// 公开路由：注册、登录
	router.POST(apiPrefix+"/user", CreateUser)

	router.POST(apiPrefix+"/user/:username", Login)

	// 需要登录的路由：统一经过 auth 中间件
	router.GET(apiPrefix+"/user/:username", auth(GetUserInfo))

	router.POST(apiPrefix+"/user/:username/videos", auth(AddNewVideo))

	router.GET(apiPrefix+"/user/:username/videos", auth(ListAllVideos))

	router.DELETE(apiPrefix+"/user/:username/videos/:vid-id", auth(DeleteVideo))

	router.POST(apiPrefix+"/videos/:vid-id/comments", auth(PostComment))

	router.GET(apiPrefix+"/videos/:vid-id/comments", auth(ShowComments))

	return router
}
