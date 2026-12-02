package taskrunner

const (
	READY_TO_DISPATCH = "d"
	READY_TO_EXECUTE  = "e"
	CLOSE             = "c"

	// VIDEO_PATH 是待删除视频所在目录，必须与 streamserver 的
	// VIDEO_DIR 指向同一个绝对路径。以前是 "./videos/"，按进程
	// 工作目录解析，scheduler 从自己目录启动时会去删 scheduler/videos/
	// （空目录），造成「数据库记录删了、磁盘文件还在」。
	VIDEO_PATH = "/home/zyw/videos/"
)

type controlChan chan string

type dataChan chan interface{}

type fn func(dc dataChan) error
