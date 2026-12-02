package main

import (
	"encoding/json"
	"html/template"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"web/config"

	"github.com/julienschmidt/httprouter"
)

type HomePage struct {
	Name string
}

type UserPage struct {
	Name string
}

func homeHandler(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	cname, err1 := r.Cookie("username")
	sid, err2 := r.Cookie("session")

	if err1 != nil || err2 != nil {
		p := &HomePage{Name: "dear 游客"}
		t, e := template.ParseFiles("./templates/home.html")
		if e != nil {
			log.Printf("Parsing template home.html error: %s", e)
			return
		}

		t.Execute(w, p)
		return
	}

	if len(cname.Value) != 0 && len(sid.Value) != 0 {
		//登录后重定向到  userhome 页面
		http.Redirect(w, r, "/userhome", http.StatusFound)
		return
	}

	// p := &HomePage{Name: "avenssi"}
	// t, e := template.ParseFiles("./templates/home.html")
	// if e != nil {
	// 	log.Printf("Parsing template home.html error: %s", e)
	// 	return
	// }

	// t.Execute(w, p)
}

func userHomeHandler(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	cname, err1 := r.Cookie("username")
	_, err2 := r.Cookie("session")

	if err1 != nil || err2 != nil {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	fname := r.FormValue("username")

	var p *UserPage
	if len(cname.Value) != 0 {
		p = &UserPage{Name: cname.Value}
	} else if len(fname) != 0 {
		p = &UserPage{Name: fname}
	}

	t, e := template.ParseFiles("./templates/userhome.html")
	if e != nil {
		log.Printf("Parsing userhome.html error: %s", e)
		return
	}

	t.Execute(w, p)
}

func apiHandler(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	if r.Method != http.MethodPost {
		re, _ := json.Marshal(ErrorRequestNotRecognized)
		io.WriteString(w, string(re))
		return
	}
	defer r.Body.Close()
	res, _ := io.ReadAll(r.Body)
	apibody := &ApiBody{}
	if err := json.Unmarshal(res, apibody); err != nil {
		re, _ := json.Marshal(ErrorRequestBodyParseFailed)
		io.WriteString(w, string(re))
		return
	}

	request(apibody, w, r)

}

// newStreamProxy 构造指向 streamserver 的反向代理。
// stream_addr 是完整地址（如 http://127.0.0.1:9000），这里不再手拼端口；
// 末尾补 "/" 是为了让 NewSingleHostReverseProxy 正确拼接路径。
func newStreamProxy() *httputil.ReverseProxy {
	target, err := url.Parse(config.GetStreamAddr())
	if err != nil || target.Host == "" {
		log.Printf("invalid stream_addr %q: %v", config.GetStreamAddr(), err)
		target, _ = url.Parse("http://127.0.0.1:9000")
	}
	if !strings.HasSuffix(target.Path, "/") {
		target.Path += "/"
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	// 视频/上传是流式响应，立即 flush，避免数据攒在缓冲区里导致播放卡顿
	proxy.FlushInterval = -1
	return proxy
}

func proxyVideoHandler(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	newStreamProxy().ServeHTTP(w, r)
}

func proxyUploadHandler(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	newStreamProxy().ServeHTTP(w, r)
}
