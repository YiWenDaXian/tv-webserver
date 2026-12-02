package main

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/julienschmidt/httprouter"
)

// safeVideoPath 把 URL 里的 vid-id 转成 VIDEO_DIR 下的安全路径。
//
// 做三层防护，防止路径穿越（如 /upload/../../etc/passwd）：
//  1. filepath.Base 去掉任何目录部分；
//  2. 拒绝空串、"."、".." 和包含路径分隔符的名字；
//  3. Join 到 VIDEO_DIR 之后，再校验父目录必须仍是 VIDEO_DIR 本身，
//     确保结果不会落到目录之外。
//
// 返回 ok=false 时调用方应返回 400。
func safeVideoPath(vid string) (string, bool) {
	name := filepath.Base(vid)
	if name == "" || name == "." || name == ".." ||
		strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") {
		return "", false
	}

	base, err := filepath.Abs(VIDEO_DIR)
	if err != nil {
		return "", false
	}
	full := filepath.Join(base, name)
	// Join 之后再做一次确认：结果必须严格位于 base 之下
	if filepath.Dir(full) != base {
		return "", false
	}
	return full, true
}

func streamHandler(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	//log.Println("Entered the streamHandler")
	//targetUrl := "http://avenssi-videos2.oss-cn-qingdao.aliyuncs.com/videos/" + p.ByName("vid-id")
	//http.Redirect(w, r, targetUrl, 301)

	vid := p.ByName("vid-id")
	vl, ok := safeVideoPath(vid)
	if !ok {
		sendErrorResponse(w, http.StatusBadRequest, "Invalid video id")
		return
	}
	video, err := os.Open(vl)

	if err != nil {
		sendErrorResponse(w, http.StatusInternalServerError, "Video not found")
		return
	}
	defer video.Close()
	info, err := video.Stat() // *os.File 的 Stat 返回 os.FileInfo
	if err != nil {
		sendErrorResponse(w, http.StatusInternalServerError, "Error occurred while fetching video info")
		return
	}
	modTime := info.ModTime() // 文件的最后修改时间
	/**
	ModTime() 返回文件最后修改时间；
	ServeContent 的 modtime 参数用于
	生成 Last-Modified、
	处理 If-Modified-Since 的 304 缓存协商、
	以及校验 Range 请求的 If-Range。
	传 time.Now() 会让这些机制失效，
	应传 video.Stat() 得到的真实 ModTime()。
	*/
	w.Header().Set("Content-Type", "video/mp4")
	http.ServeContent(w, r, "", modTime, video)
}

func uploadHandler(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	r.Body = http.MaxBytesReader(w, r.Body, MAX_UPLOAD_SIZE)
	if err := r.ParseMultipartForm(MAX_UPLOAD_SIZE); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "File is too big")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		log.Printf("Error when try to get file: %v", err)
		sendErrorResponse(w, http.StatusInternalServerError, "Internal Error")
		return
	}
	defer file.Close()

	fn, ok := safeVideoPath(p.ByName("vid-id"))
	if !ok {
		log.Printf("Reject invalid vid-id: %q", p.ByName("vid-id"))
		sendErrorResponse(w, http.StatusBadRequest, "Invalid video id")
		return
	}

	if err := os.MkdirAll(filepath.Dir(fn), 0755); err != nil {
		log.Printf("Create video dir error: %v", err)
		sendErrorResponse(w, http.StatusInternalServerError, "Internal Error")
		return
	}

	dst, err := os.Create(fn)
	if err != nil {
		log.Printf("Create file error: %v", err)
		sendErrorResponse(w, http.StatusInternalServerError, "Internal Error")
		return
	}
	defer dst.Close()

	// 流式写盘：io.Copy 以固定缓冲（默认 32KB）边读边写，
	// 峰值内存与文件大小无关，避免 io.ReadAll 把整个视频读进内存。
	n, err := io.Copy(dst, file)
	if err != nil {
		log.Printf("Copy file error: %v (wrote %d bytes)", err, n)
		// 上传中断会留下半个文件，删掉避免播放到损坏内容
		_ = os.Remove(fn)
		sendErrorResponse(w, http.StatusInternalServerError, "Internal Error")
		return
	}
	log.Printf("Uploaded %q -> %s (%d bytes)", header.Filename, fn, n)

	//ossfn := "videos/" + fn
	//path := "./videos/" + fn
	//bn := "avenssi-videos2"
	//ret := UploadToOss(ossfn, path, bn)
	//if !ret {
	//	sendErrorResponse(w, http.StatusInternalServerError, "Internal Error")
	//	return
	//}
	//
	//os.Remove(path)

	w.WriteHeader(http.StatusCreated)
	io.WriteString(w, "Uploaded successfully")
}
