package config

import (
	"encoding/json"
	"log"
	"os"
)

// Configuration 是所有服务共用的地址配置。
// 每个字段都是“完整地址”（协议 + 主机 + 端口），调用方不要再自己拼端口。
type Configuration struct {
	LBAddr        string `json:"lb_addr"`        // Nginx 负载均衡器地址，如 http://127.0.0.1:80
	ApiAddr       string `json:"api_addr"`       // api 服务地址
	StreamAddr    string `json:"stream_addr"`    // streamserver 地址（视频流、上传）
	SchedulerAddr string `json:"scheduler_addr"` // scheduler 地址（删除回调）
	WebAddr       string `json:"web_addr"`       // web 前端服务地址
	OssAddr       string `json:"oss_addr"`       // 阿里云 OSS endpoint（不带协议）
}

// defaultConfiguration 是 conf.json 缺失时的兜底值，
// 全部指向本机，便于开发环境开箱即用。
func defaultConfiguration() *Configuration {
	return &Configuration{
		LBAddr:        "http://127.0.0.1:80",
		ApiAddr:       "http://127.0.0.1:8888",
		StreamAddr:    "http://127.0.0.1:9000",
		SchedulerAddr: "http://127.0.0.1:9001",
		WebAddr:       "http://127.0.0.1:8080",
		OssAddr:       "oss-cn-beijing.aliyuncs.com",
	}
}

var configuration *Configuration

// init 在包加载时读取 ./conf.json。
// 配置缺失或解析失败时不再 panic，而是退回默认值并打印警告，
// 避免一个配置文件把整个服务启动卡死。
func init() {
	configuration = defaultConfiguration()

	file, err := os.Open("./conf.json")
	if err != nil {
		log.Printf("config: ./conf.json not found (%v), using default addresses", err)
		return
	}
	defer file.Close()

	if err := json.NewDecoder(file).Decode(configuration); err != nil {
		log.Printf("config: parse ./conf.json failed (%v), using default addresses", err)
	}
}

// getEnv 允许用环境变量覆盖配置文件，方便容器化部署。
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func GetLbAddr() string        { return getEnv("LB_ADDR", configuration.LBAddr) }
func GetApiAddr() string       { return getEnv("API_ADDR", configuration.ApiAddr) }
func GetStreamAddr() string    { return getEnv("STREAM_ADDR", configuration.StreamAddr) }
func GetSchedulerAddr() string { return getEnv("SCHEDULER_ADDR", configuration.SchedulerAddr) }
func GetWebAddr() string       { return getEnv("WEB_ADDR", configuration.WebAddr) }
func GetOssAddr() string       { return getEnv("OSS_ADDR", configuration.OssAddr) }
