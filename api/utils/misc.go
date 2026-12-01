package utils

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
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

func SendDeleteVideoRequest(id string) {
	addr := config.GetLbAddr() + ":9001"
	url := "http://" + addr + "/video-delete-record/" + id
	_, err := http.Get(url)
	if err != nil {
		log.Printf("Sending deleting video request error: %s", err)
	}
}
