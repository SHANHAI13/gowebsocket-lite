# 💬 GoWebSocket Lite

基于 WebSocket 的实时群聊系统（单机精简版），使用 Go 语言实现。

原项目 [gowebsocket](https://github.com/link1st/gowebsocket) 是分布式 IM 系统，依赖 Redis + gRPC。本版本**去掉所有外部依赖**，改用内存管理连接，适合学习和快速搭建。

## ✨ 特性

- WebSocket 长连接，支持万人同时在线
- 多房间（appID）隔离
- 心跳保活，超时自动断开
- 用户进入/离开通知
- 消息即时广播
- HTTP API：在线用户列表、查询在线状态、发送消息
- 前端聊天页面，消息左右布局

## 🚀 快速开始

### 环境要求

- Go 1.18+
- 浏览器（支持 WebSocket）

### 安装运行

```bash
# 克隆项目
git clone https://github.com/SHANHAI13/gowebsocket-lite.git
cd gowebsocket-lite

# 下载依赖
go mod tidy

# 启动服务
go run main.go
```

### 体验聊天

1. 打开浏览器，访问 `http://127.0.0.1:8080/home/index?appID=101`
2. 系统会自动分配随机昵称
3. 再开一个窗口，就能群聊了

## 📁 项目结构

```
gowebsocket-lite/
├── main.go                          # 入口文件
├── go.mod                           # 依赖管理
├── config/
│   └── app.yaml                     # 配置文件
├── common/
│   ├── error_code.go                # 错误码定义
│   └── rsp_common.go                # 响应结构体
├── models/
│   ├── request.go                   # 请求数据模型
│   ├── response.go                  # 响应数据模型
│   └── message.go                   # 消息数据模型
├── servers/
│   └── websocket/
│       ├── init_acc.go              # WebSocket 服务启动 + 协议升级
│       ├── client.go                # 客户端连接 (读/写协程)
│       ├── client_manager.go        # 连接管理器 (事件循环)
│       ├── acc_process.go           # 路由注册 + 数据分发
│       └── acc_controller.go        # Login/Heartbeat/Ping 处理器
├── controllers/
│   ├── base_controller.go           # HTTP 响应封装
│   ├── home/home_controller.go      # 聊天页面
│   ├── systems/system_controller.go # 系统状态查询
│   └── user/user_controller.go      # 用户 API
├── routers/
│   ├── web_routers.go               # HTTP 路由
│   └── acc_routers.go               # WebSocket 路由
└── views/
    └── index.tpl                    # 聊天页面模板
```

## 🔧 配置说明

编辑 `config/app.yaml`：

```yaml
app:
  logFile: log/gin.log       # 日志文件
  httpPort: 8080             # HTTP 端口
  webSocketPort: 8089        # WebSocket 端口
  httpUrl: 127.0.0.1:8080    # 对外 HTTP 地址
  webSocketUrl: 127.0.0.1:8089  # 对外 WebSocket 地址
```

## 📡 接口文档

### HTTP 接口

| 方法   | 路径                                 | 说明                    |
| ---- | ---------------------------------- | --------------------- |
| GET  | `/home/index?appID=101`            | 聊天页面                  |
| GET  | `/user/list?appID=101`             | 获取房间在线用户              |
| GET  | `/user/online?appID=101&userID=小明` | 查询用户是否在线              |
| POST | `/user/sendMessage`                | 给指定用户发消息              |
| POST | `/user/sendMessageAll`             | 给房间全员发消息              |
| GET  | `/system/state?isDebug=true`       | 系统状态（连接数、goroutine数等） |

### 发送消息请求示例

```http
POST /user/sendMessageAll
Content-Type: application/x-www-form-urlencoded

appID=101&userID=小明&msgID=123456&message=你好
```

### API 响应格式

```json
{
  "code": 200,
  "msg": "Success",
  "data": {
    "sendResults": true
  }
}
```

## 🔌 WebSocket 协议

### 连接地址

```
ws://127.0.0.1:8089/acc
```

### 数据格式

```json
{
  "seq": "时间戳-随机数",
  "cmd": "命令",
  "data": {}
}
```

### 支持的命令

| cmd         | 说明    | data                          |
| ----------- | ----- | ----------------------------- |
| `login`     | 用户登录  | `{"userID":"昵称","appID":101}` |
| `heartbeat` | 心跳保活  | `{}`                          |
| `ping`      | 连通性测试 | 无                             |

### 服务端推送格式

```json
{
  "seq": "msgID",
  "cmd": "msg",
  "response": {
    "code": 200,
    "codeMsg": "Ok",
    "data": {
      "target": "",
      "type": "text",
      "msg": "消息内容",
      "from": "发送者昵称"
    }
  }
}
```

## 🏗️ 架构说明

```
浏览器 ──HTTP──▶ Gin (8080) ──▶ 控制器 ──▶ 连接管理器
   │                                                │
   └────WebSocket──▶ wsServer (8089) ──▶ 协议升级 ──┤
                                                    │
                                          ┌─────────▼──────────┐
                                          │   ClientManager    │
                                          │                    │
                                          │  Clients map       │  ← 所有连接
                                          │  Users map         │  ← 已登录用户
                                          │  Register chan     │  ← 建立连接
                                          │  Login chan        │  ← 用户登录
                                          │  Unregister chan   │  ← 断开连接
                                          │  Broadcast chan    │  ← 全员广播
                                          └────────────────────┘
```

### 消息流程

1. 浏览器连接 WebSocket → 协议升级 → 创建 `Client` → 投递到 `Register` channel
2. 浏览器发送 `login` → `ProcessData` 路由分发 → `LoginController` → 投递到 `Login` channel
3. `EventLogin` 将用户加入 `Users map`，广播"xxx来了"
4. 浏览器每30秒发送 `heartbeat`，超时6分钟未心跳则断开
5. 消息通过 HTTP API `/user/sendMessageAll` → 遍历同房间用户 → 逐个推送到 `Send` channel → `write()` 协程发送

## 🆚 与原项目对比

| 方面        | 原项目 (v2)      | 精简版      |
| --------- | ------------- | -------- |
| 部署模式      | 分布式（多机）       | 单机       |
| Redis     | ✅ 用户状态 + 服务发现 | ❌ 内存 map |
| gRPC      | ✅ 节点间通讯       | ❌        |
| 定时任务      | ✅ task 包      | ❌        |
| 文件数 (.go) | 32 个          | 19 个     |
| 直接依赖      | 7             | 3        |

## 📝 License

MIT
