package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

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
	http.ListenAndServe(":8888", r)
}
