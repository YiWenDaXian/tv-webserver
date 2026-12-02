# MovieDash — 视频点播平台

一个用 Go 多服务 + Vue 3 构建的视频上传/播放/评论系统。

前后端分离，Nginx 作为统一入口，后端由三个独立的 Go 服务组成。

---

## 目录

- [架构](#架构)
- [技术栈](#技术栈)
- [快速开始](#快速开始)
- [接口文档](#接口文档)
- [项目结构](#项目结构)
- [配置说明](#配置说明)
- [数据库](#数据库)
- [开发指南](#开发指南)
- [常见问题](#常见问题)

---

## 架构

```
                          浏览器
                            │
                            ▼
        ┌───────────────────────────────────────┐
        │            Nginx  :80                 │
        │                                       │
        │  /           → Vue 构建产物 (dist)     │
        │  /api/       → api :8888              │
        │  /stream/    → streamserver :9000     │
        │  /scheduler/ → scheduler :9001 (仅本机)│
        └───────────────────────────────────────┘
              │              │              │
              ▼              ▼              ▼
        ┌──────────┐   ┌────────────┐  ┌───────────┐
        │   api    │   │streamserver│  │ scheduler │
        │  :8888   │   │   :9000    │  │  :9001    │
        │          │   │            │  │           │
        │ 用户管理  │   │ 视频流/上传 │  │ 异步清理  │
        │ 视频元数据│   │ 并发限流    │  │ 磁盘文件  │
        └──────────┘   └────────────┘  └───────────┘
              │              │              │
              └──────────────┴──────────────┘
                            │
                     ┌─────────────┐
                     │   MySQL     │
                     │    :3306    │
                     └─────────────┘
                            │
              ┌─────────────┴─────────────┐
              │   视频文件 /home/zyw/videos │
              └───────────────────────────┘
```

### 各服务职责

| 服务 | 端口 | 职责 | 状态 |
|---|---|---|---|
| **Nginx** | 80 | 统一入口、静态托管、反向代理 | ✅ 生产入口 |
| **api** | 8888 | 用户注册登录、视频元数据、评论 | ✅ |
| **streamserver** | 9000 | 视频上传、流式播放、并发限流 | ✅ |
| **scheduler** | 9001 | 异步删除磁盘视频文件（3 秒轮询） | ✅ 仅本机访问 |
| **frontend** | 5173(dev) | Vue 3 单页应用 | ✅ |
| ~~web~~ | ~~8080~~ | ~~旧的 Go 模板渲染 + 手工转发~~ | ❌ 已退役 |

> `web/` 是升级前的老实现（jQuery + Go template），已由 Vue + Nginx 取代。代码保留作参考，不再使用。  可在main分支查看具体操作

---

## 技术栈

### 后端

| 组件 | 版本 | 说明 |
|---|---|---|
| Go | 1.24 / 1.25 | api 与 scheduler 用 1.25，其余 1.24 |
| [httprouter](https://github.com/julienschmidt/httprouter) | v1.3.0 | 轻量 HTTP 路由 |
| [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql) | v1.11.0 | MySQL 驱动 |
| [sonyflake](https://github.com/sony/sonyflake) | v2.2.0 | 雪花 ID 生成 |
| [aliyun-oss-go-sdk](https://github.com/aliyun/aliyun-oss-go-sdk) | v3.0.2 | OSS（预留，当前未启用） |

### 前端

| 组件 | 版本 |
|---|---|
| Vue | 3.5 |
| Vite | 8.4 |
| Arco Design Vue | 2.59 |
| Pinia | 4.1 |
| Vue Router | 5.6 |
| Axios | 1.21 |

### 基础设施

- **Nginx** 1.28 — 反向代理 + 静态托管
- **MySQL** 8.0 — 数据持久化

---

## 快速开始

### 前置要求

- Go 1.24+
- Node.js 20+（推荐 22）
- MySQL 8.0
- Nginx

### 1. 准备数据库

```sql
CREATE DATABASE vedio_server DEFAULT CHARSET utf8mb4;

USE vedio_server;

CREATE TABLE users (
  id         INT AUTO_INCREMENT PRIMARY KEY,
  login_name VARCHAR(64) NOT NULL UNIQUE,
  pwd        VARCHAR(128) NOT NULL
);

CREATE TABLE video_info (
  id            VARCHAR(64) PRIMARY KEY,
  author_id     INT NOT NULL,
  name          TEXT,
  display_ctime TEXT,
  create_time   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE comments (
  id        VARCHAR(64) PRIMARY KEY,
  video_id  VARCHAR(64) NOT NULL,
  author_id INT NOT NULL,
  content   TEXT,
  time      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE sessions (
  session_id VARCHAR(64) PRIMARY KEY,
  user_name  VARCHAR(64) NOT NULL,
  ttl        BIGINT NOT NULL
);

CREATE TABLE video_del_rec (
  video_id VARCHAR(64) NOT NULL,
  task_id  VARCHAR(64) NOT NULL,
  auth_id  INT
);
```

### 2. 准备视频目录

```bash
mkdir -p /home/zyw/videos
```

> 路径在 `streamserver/defs.go` 和 `scheduler/taskrunner/defs.go` 里配置，两边必须一致。

### 3. 启动后端服务

```bash
export PATH=/usr/local/go/bin:$PATH
cd ~/go/webserver

# 三个服务各开一个终端，或者用 & 后台跑
cd streamserver && go run . &
cd ../api       && go run . &
cd ../scheduler && go run . &
```

验证：

```bash
curl http://127.0.0.1:8888/api/user/probe   # 期望 401（未登录）
curl http://127.0.0.1:9000/stream/videos/x  # 期望 404（文件不存在）
curl http://127.0.0.1:9001/scheduler/video-delete-record/x  # 期望 200
```

### 4. 构建前端

```bash
cd frontend
npm install          # 首次
npm run build        # 产物输出到 dist/
```

### 5. 配置并启动 Nginx

```bash
sudo cp nignx/webserver.nginx.conf /etc/nginx/sites-available/webserver
sudo ln -sf /etc/nginx/sites-available/webserver /etc/nginx/sites-enabled/webserver
sudo rm -f /etc/nginx/sites-enabled/default

# 让 www-data 能读取项目目录（若 /home/zyw 是 750）
sudo chmod o+x /home/zyw

sudo nginx -t && sudo systemctl reload nginx
```

### 6. 访问

打开 **http://localhost**

---

## 接口文档

所有请求都经过 Nginx，路径前缀与后端路由一致，不做任何 rewrite。

### 认证方式

除注册和登录外，所有接口都需要请求头：

```
X-Session-Id: <session_id>
```

Session 有效期 30 分钟。

### 1. 用户

| 方法 | 路径 | 说明 | 需要认证 |
|---|---|---|---|
| POST | `/api/user` | 注册 | ❌ |
| POST | `/api/user/:username` | 登录 | ❌ |
| GET | `/api/user/:username` | 获取用户信息 | ✅ |

**注册 / 登录请求体**

```json
{ "user_name": "alice", "pwd": "123456" }
```

**响应**

```json
{ "success": true, "session_id": "101503711427175735" }
```

**获取用户信息响应**

```json
{ "id": 1 }
```

### 2. 视频

| 方法 | 路径 | 说明 | 需要认证 |
|---|---|---|---|
| POST | `/api/user/:username/videos` | 创建视频记录 | ✅ |
| GET | `/api/user/:username/videos` | 视频列表 | ✅ |
| DELETE | `/api/user/:username/videos/:vid-id` | 删除视频 | ✅ |

**创建视频请求体**

```json
{ "author_id": 1, "name": "我的视频" }
```

**视频列表响应**

```json
{
  "videos": [
    {
      "id": "101505276087117111",
      "author_id": 1,
      "name": "我的视频",
      "display_ctime": "2026-12-02 14:04:19"
    }
  ]
}
```

> 空列表返回 `{"videos": []}`，不是 `null`。

### 3. 视频流（streamserver）

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/stream/upload/:vid-id` | 上传（multipart，字段名 `file`） |
| GET | `/stream/videos/:vid-id` | 播放（支持 Range） |

上传限制 50MB，并发上限 10。

### 4. 评论

| 方法 | 路径 | 说明 | 需要认证 |
|---|---|---|---|
| POST | `/api/videos/:vid-id/comments` | 发表评论 | ✅ |
| GET | `/api/videos/:vid-id/comments` | 评论列表 | ✅ |

**发表评论请求体**

```json
{ "author_id": 1, "content": "很好看" }
```

**评论列表响应**

```json
{
  "comments": [
    {
      "id": "101505291085948215",
      "video_id": "101505276087117111",
      "author": "alice",
      "content": "很好看"
    }
  ]
}
```

### 5. 错误格式

```json
{ "error": "描述", "error_code": "001" }
```

| 状态码 | 含义 |
|---|---|
| 401 | 未登录或 session 过期 |
| 400 | 请求体格式错误 / 文件名非法 / 文件过大 |
| 404 | 资源不存在 |
| 500 | 数据库或内部错误 |

---

## 项目结构

```
webserver/
├── api/                      # 业务 API 服务 (:8888)
│   ├── config/               # 配置读取
│   ├── dbops/                # 数据库操作
│   ├── defs/                 # 数据结构
│   ├── handler/              # HTTP 处理
│   │   ├── auth.go           # 会话校验
│   │   ├── handler.go        # 各接口实现
│   │   └── router.go         # 路由注册（/api 前缀）
│   ├── session/              # 会话管理
│   ├── utils/                # 雪花 ID、scheduler 调用
│   ├── conf.json
│   └── main.go
│
├── streamserver/             # 视频流服务 (:9000)
│   ├── config/
│   ├── defs.go               # VIDEO_DIR 等常量
│   ├── handlers.go           # 上传（流式）/ 播放
│   ├── limiter.go            # 并发限流
│   ├── main.go               # /stream 前缀
│   └── conf.json
│
├── scheduler/                # 异步清理服务 (:9001)
│   ├── dbops/
│   ├── taskrunner/
│   │   ├── defs.go           # VIDEO_PATH
│   │   ├── runner.go         # 调度循环
│   │   ├── task.go           # 删文件逻辑
│   │   └── tsmain.go
│   ├── main.go               # /scheduler 前缀
│   └── conf.json
│
├── frontend/                 # Vue 3 前端
│   ├── src/
│   │   ├── api/              # axios 封装
│   │   │   ├── index.js      # 实例 + 拦截器
│   │   │   ├── user.js
│   │   │   ├── video.js
│   │   │   └── comment.js
│   │   ├── components/
│   │   │   ├── AppHeader.vue
│   │   │   ├── VideoPlayer.vue
│   │   │   ├── VideoList.vue
│   │   │   ├── CommentList.vue
│   │   │   └── UploadModal.vue
│   │   ├── views/
│   │   │   ├── LoginView.vue
│   │   │   └── UserHomeView.vue
│   │   ├── router/index.js   # 路由 + 登录守卫
│   │   ├── stores/auth.js    # Pinia 登录态
│   │   ├── utils/cookie.js
│   │   ├── App.vue
│   │   ├── main.js
│   │   └── style.css
│   ├── vite.config.js        # 开发代理
│   └── package.json
│
├── nignx/
│   └── webserver.nginx.conf  # Nginx 站点配置
│
├── specs/                    # 改造设计文档
│   ├── 01-go-backend-prefix.md
│   ├── 02-nginx.md
│   ├── 03-vue-frontend.md
│   └── webserver.nginx.conf
│
├── web/                      # 【已退役】旧的 Go 模板服务
├── templates/                # 【已退役】旧的 HTML/jQuery 模板
├── build.sh
└── script.txt                # Nginx 启停速查
```

---

## 配置说明

每个服务目录下都有 `conf.json`：

```json
{
  "lb_addr":        "http://127.0.0.1:80",
  "api_addr":       "http://127.0.0.1:8888",
  "stream_addr":    "http://127.0.0.1:9000",
  "scheduler_addr": "http://127.0.0.1:9001",
  "web_addr":       "http://127.0.0.1:8080",
  "oss_addr":       "oss-cn-beijing.aliyuncs.com"
}
```

支持环境变量覆盖：

| 环境变量 | 对应配置 |
|---|---|
| `LB_ADDR` | lb_addr |
| `API_ADDR` | api_addr |
| `STREAM_ADDR` | stream_addr |
| `SCHEDULER_ADDR` | scheduler_addr |
| `WEB_ADDR` | web_addr |
| `OSS_ADDR` | oss_addr |

### 关键常量

| 常量 | 位置 | 值 |
|---|---|---|
| `VIDEO_DIR` | `streamserver/defs.go` | `/home/zyw/videos/` |
| `VIDEO_PATH` | `scheduler/taskrunner/defs.go` | `/home/zyw/videos/` |
| `MAX_UPLOAD_SIZE` | `streamserver/defs.go` | 50MB |
| 并发上限 | `streamserver/main.go` | 10 |

> ⚠️ `VIDEO_DIR` 和 `VIDEO_PATH` **必须指向同一个绝对路径**，否则会出现「数据库记录删了但磁盘文件还在」。

---

## 数据库

库名：`vedio_server`（注意拼写）

| 表 | 说明 |
|---|---|
| `users` | 用户账号 |
| `video_info` | 视频元数据 |
| `comments` | 评论 |
| `sessions` | 会话（用于重启后恢复） |
| `video_del_rec` | 待删除视频队列（scheduler 消费） |

### 视频 ID

用 [sonyflake](https://github.com/sony/sonyflake) 生成雪花 ID，例如 `101505276087117111`。

同时作为**磁盘文件名**：

```
/home/zyw/videos/101505276087117111
```

所以创建视频是两步：先 `POST /api/user/:u/videos` 拿 ID，再 `POST /stream/upload/:id` 传文件。

---

## 开发指南

### 前端开发（热更新）

```bash
cd frontend
npm run dev
```

访问 **http://127.0.0.1:5173**

Vite 代理会把 `/api`、`/stream`、`/scheduler` 转发到对应后端端口，与生产环境的 Nginx 行为一致，**代码里没有任何硬编码地址**。

> 如果 Windows 浏览器访问不到 5173，把 `vite.config.js` 里的 `host: '127.0.0.1'` 改成 `host: '0.0.0.0'`。

### npm 镜像

如果 `npm install` 很慢，切换镜像：

```bash
npm config set registry https://registry.npmmirror.com
```

### 后端调试

VS Code 里打开项目根目录，launch.json 用**目录**方式启动（不要指定单个 `.go` 文件）：

```json
{
  "program": "${workspaceFolder}/api"
}
```

> `go run main.go` 只编译单个文件，会报 `undefined: CreateUser` 之类的错误。

---

## 常见问题

### 502 Bad Gateway

后端没启动。检查：

```bash
curl http://127.0.0.1:8888/
tail -f /tmp/webserver-logs/api.log
```

### `/api` 一直 404

检查 Nginx 的 `proxy_pass` 是否误加了尾斜杠：

```nginx
proxy_pass http://api_backend;    # ✅ 正确
proxy_pass http://api_backend/;   # ❌ 会剥掉 /api
```

### 静态文件 403

`/home/zyw` 权限太严，www-data 进不去：

```bash
chmod o+x /home/zyw
```

### 删了视频但磁盘文件还在

检查 `VIDEO_DIR` 与 `VIDEO_PATH` 是否一致，以及 scheduler 是否在运行。

### 视频播放卡顿

确认 Nginx 的 `/stream/` 里有：

```nginx
proxy_buffering off;
proxy_request_buffering off;
```

### 上传报 400

超过 `MAX_UPLOAD_SIZE`（50MB）。

### 刷新 /userhome 返回 404

Nginx 缺少 history 模式回落：

```nginx
location / {
    try_files $uri $uri/ /index.html;
}
```

---

## 待办 / 可改进项

- [ ] 前端 JS 包 1.26MB，Arco Design 可改按需引入
- [ ] 密码明文存储，应加 bcrypt
- [ ] Session 存在进程内存，多实例部署会失效
- [ ] `streamserver` 和 `scheduler` 的端口写死，应改为配置项
- [ ] 未实现视频转码、缩略图
- [ ] OSS 上传代码已引入但未启用

---

## License

个人学习项目。
