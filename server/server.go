package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
)

type chatServer struct {
	addrUsers map[string]string // 存储客户端地址和用户名
	// 存储所有客户端连接
	clients     map[string]*websocket.Conn
	multiplexer *http.ServeMux
	mutex       sync.RWMutex
}

// 正确初始化：必须初始化 multiplexer
func newChatServer() *chatServer {
	cs := &chatServer{
		addrUsers:   make(map[string]string),
		clients:     make(map[string]*websocket.Conn),
		multiplexer: http.NewServeMux(),
	}
	cs.multiplexer.HandleFunc("/ws", cs.handleBroadcast)            // 群聊路由
	cs.multiplexer.HandleFunc("/ws/private", cs.handlePrivate)      // 私聊路由
	cs.multiplexer.Handle("/", http.FileServer(http.Dir("./html"))) // 静态文件服务
	return cs
}

// 添加客户端
func (cs *chatServer) addClient(conn *websocket.Conn, addr, username string) {
	cs.mutex.Lock()
	defer cs.mutex.Unlock()
	cs.addrUsers[addr] = username
	cs.clients[addr] = conn
}

// 移除客户端
func (cs *chatServer) removeClient(addr string) {
	cs.mutex.Lock()
	defer cs.mutex.Unlock()
	delete(cs.clients, addr)
	delete(cs.addrUsers, addr)
}

// 根据用户名获取客户端连接地址
func (cs *chatServer) getAddrByUsername(username string) (string, bool) {
	cs.mutex.RLock()
	defer cs.mutex.RUnlock()
	for addr, user := range cs.addrUsers {
		if user == username {
			return addr, true
		}
	}
	return "", false
}

// 私聊：发送消息给指定用户
func (cs *chatServer) sendToUser(senderAddr, targetUsername string, msgType websocket.MessageType, message []byte) error {
	cs.mutex.RLock()
	defer cs.mutex.RUnlock()

	targetAddr, exists := cs.getAddrByUsername(targetUsername)
	if !exists {
		return errors.New("用户不存在")
	}

	conn, exists := cs.clients[targetAddr]
	if !exists {
		return errors.New("连接不存在")
	}

	err := conn.Write(context.Background(), msgType, message)
	if err != nil {
		log.Println("私聊发送失败:", err)
		return err
	}
	return nil
}

// 私聊路由处理：通过 URL 参数指定发送者和接收者
// URL 格式: /ws/private?from=用户名&to=目标用户名
func (cs *chatServer) handlePrivate(w http.ResponseWriter, r *http.Request) {
	fromUsername := r.URL.Query().Get("from")
	toUsername := r.URL.Query().Get("to")

	if fromUsername == "" {
		http.Error(w, "缺少 from 参数", http.StatusBadRequest)
		return
	}
	if toUsername == "" {
		http.Error(w, "缺少 to 参数", http.StatusBadRequest)
		return
	}

	opts := &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	}

	conn, err := websocket.Accept(w, r, opts)
	if err != nil {
		log.Println("私聊连接升级失败:", err)
		return
	}
	defer func() {
		_ = conn.Close(websocket.StatusNormalClosure, "")
	}()

	log.Printf("私聊连接建立: %s -> %s", fromUsername, toUsername)

	for {
		var message []byte
		msgType, message, err := conn.Read(context.Background())
		if err != nil {
			log.Printf("私聊连接断开: %s -> %s", fromUsername, toUsername)
			break
		}

		log.Printf("私聊消息 [%s -> %s]: %s", fromUsername, toUsername, message)

		privateMessage := []byte("{\"type\":\"message\",\"from\":\"" + fromUsername + "\",\"content\":\"" + string(message) + "\",\"isPrivate\":true}")
		err = cs.sendToUser("", toUsername, msgType, privateMessage)
		if err != nil {
			errorMsg := []byte("{\"type\":\"system\",\"content\":\"用户 [" + toUsername + "] 不存在或离线\"}")
			_ = conn.Write(context.Background(), msgType, errorMsg)
		} else {
			// 发送成功回执
			successMsg := []byte("{\"type\":\"system\",\"content\":\"消息已发送给 [" + toUsername + "]\"}")
			_ = conn.Write(context.Background(), msgType, successMsg)
		}
	}
}

// 广播消息给所有客户端（排除发送者）
func (cs *chatServer) broadcast(sender *websocket.Conn, msgType websocket.MessageType, message []byte) {
	cs.mutex.RLock()
	defer cs.mutex.RUnlock()

	for addr, conn := range cs.clients {
		if conn == sender {
			continue
		}
		err := conn.Write(context.Background(), msgType, message)
		if err != nil {
			log.Println("广播失败:", err)
			_ = conn.Close(websocket.StatusInternalError, "广播失败")
			cs.removeClient(addr)
		}
	}
}

// 广播消息给所有客户端（包括发送者）
func (cs *chatServer) broadcastAll(msgType websocket.MessageType, message []byte) {
	cs.mutex.RLock()
	defer cs.mutex.RUnlock()

	for addr, conn := range cs.clients {
		err := conn.Write(context.Background(), msgType, message)
		if err != nil {
			log.Println("广播失败:", err)
			_ = conn.Close(websocket.StatusInternalError, "广播失败")
			cs.removeClient(addr)
		}
	}
}

// 获取所有在线用户列表
func (cs *chatServer) getOnlineUsers() []string {
	cs.mutex.RLock()
	defer cs.mutex.RUnlock()

	var users []string
	for _, user := range cs.addrUsers {
		users = append(users, user)
	}
	return users
}

// 广播在线用户列表给所有客户端
func (cs *chatServer) broadcastUserList() {
	users := cs.getOnlineUsers()
	var usersJSON string
	if len(users) == 0 {
		usersJSON = `{"type":"userlist","users":[]}`
	} else {
		usersJSON = "{\"type\":\"userlist\",\"users\":[\"" + joinStrings(users, "\",\"") + "\"]}"
	}
	cs.broadcastAll(websocket.MessageText, []byte(usersJSON))
}

// 字符串切片连接
func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}

// 处理广播连接
func (cs *chatServer) handleBroadcast(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("username")
	if username == "" {
		username = r.RemoteAddr
	}

	opts := &websocket.AcceptOptions{
		InsecureSkipVerify: true, // 开发环境关闭跨域校验
	}

	conn, err := websocket.Accept(w, r, opts)
	if err != nil {
		log.Println("升级失败:", err)
		return
	}
	defer func() {
		_ = conn.Close(websocket.StatusNormalClosure, "")
	}()

	cs.addClient(conn, r.RemoteAddr, username)
	log.Println("客户端已连接:", username, "当前连接数:", len(cs.clients))

	// 用户加入后广播用户列表
	cs.broadcastUserList()

	defer func() {
		cs.removeClient(r.RemoteAddr)
		log.Println("客户端断开:", username)
		// 用户离开后广播用户列表
		cs.broadcastUserList()
	}()

	// 循环读取消息
	for {
		var message []byte
		msgType, message, err := conn.Read(context.Background())
		if err != nil {
			log.Println("客户端断开:", username)
			break
		}

		msgStr := string(message)
		log.Printf("收到 [%s]: %s", username, msgStr)

		// 默认广播
		broadcastMsg := []byte("{\"type\":\"message\",\"from\":\"" + username + "\",\"content\":\"" + msgStr + "\",\"isPrivate\":false}")
		cs.broadcast(conn, msgType, broadcastMsg)
	}
}

func main() {
	cs := newChatServer()

	s := &http.Server{
		Handler:      cs.multiplexer,
		Addr:         ":8080",
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 10,
	}

	log.Println("WebSocket 服务启动 :8080")
	if err := s.ListenAndServe(); err != nil {
		log.Fatal("服务启动失败:", err)
	}
}
