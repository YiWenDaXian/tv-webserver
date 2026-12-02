package utils

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"webserver/api/config"

	"github.com/sony/sonyflake/v2"
)

var (
	sf  *sonyflake.Sonyflake
	err error
)

// init函数在包被加载时执行，主要用于初始化数据库连接
func init() {

	machineIDFunc := func() (int, error) {
		v := os.Getenv("MACHINE_ID")
		if v == "" {
			v = "9527"
		}
		id, err := strconv.ParseUint(v, 10, 16)
		if err != nil {
			return 0, fmt.Errorf("MACHINE_ID 必须是 0-65535 的整数: %w", err)
		}
		return int(id), nil
	}

	sf, err = sonyflake.New(sonyflake.Settings{MachineID: machineIDFunc})
}
func GetCurrentTimestampSec() int {
	ts, _ := strconv.Atoi(strconv.FormatInt(time.Now().UnixNano()/1000000000, 10))
	return ts
}

func NewSnowId() (string, error) {
	if sf == nil {
		log.Fatalf("sonyflake 初始化失败: %v", err)
		return "", fmt.Errorf("sonyflake 初始化失败: %v", err)
	}
	id, err := sf.NextID()
	if err != nil {
		log.Fatalf("生成唯一 ID 失败: %v", err)
		return "", fmt.Errorf("生成唯一 ID 失败: %v", err)
	}
	return strconv.FormatInt(id, 10), nil
}

// SendDeleteVideoRequest 通知 scheduler 记录一条视频删除任务。
// scheduler_addr 是完整地址（如 http://127.0.0.1:9001），不再手拼端口。
func SendDeleteVideoRequest(id string) {
	url := strings.TrimRight(config.GetSchedulerAddr(), "/") + "/scheduler/video-delete-record/" + id
	resp, err := http.Get(url)
	if err != nil {
		log.Printf("Sending deleting video request error: %s", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Printf("Sending deleting video request got status %d", resp.StatusCode)
	}
}
