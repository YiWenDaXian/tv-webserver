package main

import (
	"io"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func CreateUser(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	io.WriteString(w, "Create USer Handler")
}

func Login(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	id := p.ByName("id")
	io.WriteString(w, "User ID: "+id)
}
