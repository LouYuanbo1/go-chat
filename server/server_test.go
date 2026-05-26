package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewChatServer(t *testing.T) {
	cs := newChatServer()

	assert.NotNil(t, cs, "chatServer 不应为 nil")
	assert.NotNil(t, cs.addrUsers, "addrUsers map 不应为 nil")
	assert.NotNil(t, cs.clients, "clients map 不应为 nil")
	assert.NotNil(t, cs.multiplexer, "multiplexer 不应为 nil")
	assert.Empty(t, cs.addrUsers, "初始时 addrUsers 应为空")
	assert.Empty(t, cs.clients, "初始时 clients 应为空")
}

func TestAddAndRemoveClient(t *testing.T) {
	cs := newChatServer()

	addr := "127.0.0.1:12345"
	username := "testuser"

	cs.addClient(nil, addr, username)

	assert.Len(t, cs.addrUsers, 1, "添加客户端后 addrUsers 长度应为 1")
	assert.Len(t, cs.clients, 1, "添加客户端后 clients 长度应为 1")
	assert.Equal(t, username, cs.addrUsers[addr], "addrUsers 中应存储正确的用户名")

	cs.removeClient(addr)

	assert.Len(t, cs.addrUsers, 0, "移除客户端后 addrUsers 应为空")
	assert.Len(t, cs.clients, 0, "移除客户端后 clients 应为空")
}

func TestGetAddrByUsername(t *testing.T) {
	cs := newChatServer()

	cs.addClient(nil, "127.0.0.1:12345", "user1")
	cs.addClient(nil, "127.0.0.1:12346", "user2")

	t.Run("存在的用户", func(t *testing.T) {
		addr, exists := cs.getAddrByUsername("user1")
		assert.True(t, exists, "应找到用户 user1")
		assert.Equal(t, "127.0.0.1:12345", addr, "应返回正确的地址")
	})

	t.Run("不存在的用户", func(t *testing.T) {
		addr, exists := cs.getAddrByUsername("nonexistent")
		assert.False(t, exists, "不应找到不存在的用户")
		assert.Empty(t, addr, "地址应为空")
	})
}

func TestGetOnlineUsers(t *testing.T) {
	cs := newChatServer()

	t.Run("空用户列表", func(t *testing.T) {
		users := cs.getOnlineUsers()
		assert.Empty(t, users, "空服务器应返回空用户列表")
	})

	cs.addClient(nil, "127.0.0.1:12345", "user1")
	cs.addClient(nil, "127.0.0.1:12346", "user2")

	t.Run("多个用户", func(t *testing.T) {
		users := cs.getOnlineUsers()
		assert.Len(t, users, 2, "应返回 2 个用户")
		assert.Contains(t, users, "user1", "应包含 user1")
		assert.Contains(t, users, "user2", "应包含 user2")
	})
}

func TestJoinStrings(t *testing.T) {
	t.Run("空切片", func(t *testing.T) {
		result := joinStrings([]string{}, ",")
		assert.Empty(t, result, "空切片应返回空字符串")
	})

	t.Run("单个元素", func(t *testing.T) {
		result := joinStrings([]string{"a"}, ",")
		assert.Equal(t, "a", result, "单个元素应返回元素本身")
	})

	t.Run("多个元素", func(t *testing.T) {
		result := joinStrings([]string{"a", "b", "c"}, ",")
		assert.Equal(t, "a,b,c", result, "多个元素应用分隔符连接")
	})

	t.Run("空字符串元素", func(t *testing.T) {
		result := joinStrings([]string{"", "b", ""}, "-")
		assert.Equal(t, "-b-", result, "应正确处理空字符串元素")
	})
}

func TestSendToUser(t *testing.T) {
	cs := newChatServer()

	t.Run("用户不存在", func(t *testing.T) {
		err := cs.sendToUser("", "nonexistent", 0, []byte("test"))
		assert.Error(t, err, "发送给不存在的用户应返回错误")
		assert.Contains(t, err.Error(), "用户不存在", "错误信息应包含'用户不存在'")
	})
}
