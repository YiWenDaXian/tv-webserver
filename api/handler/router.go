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

// RegisterHandler 注册 api server 的路由
func RegisterHandler() *httprouter.Router {
	router := httprouter.New()

	// 公开路由：注册、登录
	router.POST("/user", CreateUser)

	router.POST("/user/:username", Login)

	// 需要登录的路由：统一经过 auth 中间件
	router.GET("/user/:username", auth(GetUserInfo))

	router.POST("/user/:username/videos", auth(AddNewVideo))

	router.GET("/user/:username/videos", auth(ListAllVideos))

	router.DELETE("/user/:username/videos/:vid-id", auth(DeleteVideo))

	router.POST("/videos/:vid-id/comments", auth(PostComment))

	router.GET("/videos/:vid-id/comments", auth(ShowComments))

	return router
}
