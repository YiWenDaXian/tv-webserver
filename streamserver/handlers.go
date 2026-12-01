package main

import (
	"io"
	"log"
	"net/http"
	"os"

	"github.com/julienschmidt/httprouter"
)

func streamHandler(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	//log.Println("Entered the streamHandler")
	//targetUrl := "http://avenssi-videos2.oss-cn-qingdao.aliyuncs.com/videos/" + p.ByName("vid-id")
	//http.Redirect(w, r, targetUrl, 301)

	vid := p.ByName("vid-id")
	vl := VIDEO_DIR + vid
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

	file, _, err := r.FormFile("file")
	if err != nil {
		log.Printf("Error when try to get file: %v", err)
		sendErrorResponse(w, http.StatusInternalServerError, "Internal Error")
		return
	}

	data, err := io.ReadAll(file)
	if err != nil {
		log.Printf("Read file error: %v", err)
		sendErrorResponse(w, http.StatusInternalServerError, "Internal Error")
	}

	fn := p.ByName("vid-id")
	err = os.WriteFile(VIDEO_DIR+fn, data, 0666)
	if err != nil {
		log.Printf("Write file error: %v", err)
		sendErrorResponse(w, http.StatusInternalServerError, "Internal Error")
		return
	}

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
