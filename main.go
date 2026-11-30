package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

type middleWareHandler struct {
	r *httprouter.Router
}

func NewMiddleWareHandler(r *httprouter.Router) http.Handler {
	m := middleWareHandler{}
	m.r = r
	return m
}
func (m middleWareHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	//check session
	m.r.ServeHTTP(w, r)
}
func RegisterHandler() *httprouter.Router {
	router := httprouter.New()

	router.POST("/user", CreateUser)
	router.POST("/user/:id", Login)
	router.GET("/videos/:vid-id/comments", Login)
	router.GET("/videos/:vid-id/comments", Login)
	router.DELETE("/videos/:vid-id/comments/:comment-id", Login)

	return router
}
func main() {
	r := RegisterHandler()
	mh := NewMiddleWareHandler(r)
	http.ListenAndServe(":8888", mh)
}
