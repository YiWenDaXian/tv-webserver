package main

const (
	// VIDEO_DIR 是视频文件的存储目录，必须是绝对路径。
	// 以前是 "./videos/"，依赖进程启动时的工作目录——streamserver 与
	// scheduler 各自从自己的目录启动时会解析到两个不同的 videos/，
	// 导致「删了记录但磁盘文件还在」。改成绝对路径后与启动目录无关。
	VIDEO_DIR = "/home/zyw/videos/"

	MAX_UPLOAD_SIZE = 1024 * 1024 * 50 //50MB
)
