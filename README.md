# go-chat

一个简单的 Go 语言聊天室服务器，使用 WebSocket 实现实时通信。

## 功能特性

- ✅ **群聊功能** - 支持多用户实时群聊
- ✅ **私聊功能** - 支持一对一私密聊天
- ✅ **在线用户列表** - 实时显示在线用户
- ✅ **命令行客户端** - 提供命令行聊天客户端
- ✅ **Web 客户端** - 提供 Web 浏览器聊天界面

## 技术栈

- **语言**: Go 1.18+
- **WebSocket**: github.com/coder/websocket
- **测试框架**: github.com/stretchr/testify

## 项目结构

```
go-chat/
├── server/           # 服务端代码
│   ├── server.go     # 主服务文件
│   └── server_test.go # 单元测试
├── client/           # 客户端代码
│   └── client.go     # 命令行客户端
├── html/             # Web 客户端
│   ├── index.html    # 主页
│   └── client.html   # 聊天界面
├── go.mod            # Go 模块依赖
├── go.sum            # 依赖校验
└── README.md         # 项目说明
```

## 快速开始

### 1. 安装依赖

```bash
go mod download
```

### 2. 编译运行

**启动服务器：**

```bash
cd server
go run server.go
```

服务器将在 `http://localhost:8080` 启动。

**启动命令行客户端：**

```bash
cd client
go run client.go
```

### 3. 使用 Web 客户端

打开浏览器访问 `http://localhost:8080`

## API 接口

### WebSocket 连接

**群聊连接：**
```
ws://localhost:8080/ws?username=用户名
```

**私聊连接：**
```
ws://localhost:8080/ws/private?from=发送者&to=接收者
```

### 消息格式

服务器发送的消息为 JSON 格式：

```json
{
  "type": "message",
  "from": "用户名",
  "content": "消息内容",
  "isPrivate": false
}
```

用户列表消息：

```json
{
  "type": "userlist",
  "users": ["user1", "user2", "user3"]
}
```

系统消息：

```json
{
  "type": "system",
  "content": "系统提示信息"
}
```

## 使用命令行客户端

1. 运行客户端后输入用户名
2. 直接输入消息发送到群聊
3. 使用 `@用户名: 消息` 格式发送私聊
4. 输入 `exit` 退出客户端

## 运行测试

```bash
go test -v ./server/
```

## 许可证

MIT License

## 作者

Go Chat - A simple WebSocket chat server