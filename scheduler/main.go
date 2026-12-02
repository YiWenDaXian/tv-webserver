package main

import (
	"net/http"
	"scheduler/taskrunner"

	"github.com/julienschmidt/httprouter"
)

// schedulerPrefix 是 scheduler 的统一路由前缀。
// 注意：api/utils/misc.go 里的 SendDeleteVideoRequest 必须同步带上这个前缀。
const schedulerPrefix = "/scheduler"

func RegisterHandlers() *httprouter.Router {
	router := httprouter.New()

	router.GET(schedulerPrefix+"/video-delete-record/:vid-id", vidDelRecHandler)

	return router
}

func main() {
	go taskrunner.Start()
	r := RegisterHandlers()
	http.ListenAndServe(":9001", r)
}
