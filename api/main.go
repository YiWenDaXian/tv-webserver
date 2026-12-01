package main

import (
	"log"
	"net/http"

	"webserver/api/handler"
	"webserver/api/session"
)

func Prepare() {
	session.LoadSessionFromDB()
}
func main() {
	Prepare()
	r := handler.RegisterHandler()
	mh := handler.NewMiddleWareHandler(r)

	log.Printf("api server listening on %s", ":8888")
	if err := http.ListenAndServe(":8888", mh); err != nil {
		log.Fatalf("api server stopped: %v", err)
	}
}
