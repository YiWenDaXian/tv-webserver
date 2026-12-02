package main

import (
	"log"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

type middleWareHandler struct {
	r *httprouter.Router
	l *ConnLimiter
}

func NewMiddleWareHandler(r *httprouter.Router, cc int) http.Handler {
	m := middleWareHandler{}
	m.r = r
	m.l = NewConnLimiter(cc)
	return m
}
func (m middleWareHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !m.l.GetConn() {
		sendErrorResponse(w, http.StatusTooManyRequests, "Too many requests")
		return
	}
	defer m.l.ReleaseConn()
	m.r.ServeHTTP(w, r)
}

// streamPrefix 是 streamserver 的统一路由前缀，由 Nginx 的 location /stream/ 原样透传。
const streamPrefix = "/stream"

func RegisterHandlers() *httprouter.Router {
	router := httprouter.New()

	router.GET(streamPrefix+"/videos/:vid-id", streamHandler)

	router.POST(streamPrefix+"/upload/:vid-id", uploadHandler)

	//router.GET("/testpage", testPageHandler)

	return router
}

func main() {
	r := RegisterHandlers()
	log.Printf("stream server listening on %s", ":9000")
	if err := http.ListenAndServe(":9000", NewMiddleWareHandler(r, 10)); err != nil {
		log.Fatalf("stream server stopped: %v", err)
	}
}
