package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

// client 代表一个连上来的连接。
// 每个连接一个 goroutine 读，广播时用一个全局 map 找所有 client 写。
type client struct {
	conn   net.Conn
	name   string
	writer *bufio.Writer
}

// hub 是所有在线 client 的总管。
// mu 保护 clients map；broadcast 是全局发消息的管道。
type hub struct {
	mu         sync.RWMutex
	clients    map[*client]struct{}
	broadcast  chan string
	register   chan *client
	unregister chan *client
}

func newHub() *hub {
	return &hub{
		clients:    make(map[*client]struct{}),
		broadcast:  make(chan string, 256),
		register:   make(chan *client),
		unregister: make(chan *client),
	}
}

// run 是 hub 的主循环，单 goroutine 处理所有上下线和广播，
// 避免多个 writer 抢同一个 client 的连接导致写出乱序。
func (h *hub) run() {
	for {
		select {
		case c := <-h.register:
			h.mu.Lock()
			h.clients[c] = struct{}{}
			h.mu.Unlock()
			h.broadcast <- fmt.Sprintf("[系统] %s 进入了聊天室", c.name)

		case c := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[c]; ok {
				delete(h.clients, c)
				h.mu.Unlock()
				h.broadcast <- fmt.Sprintf("[系统] %s 离开了聊天室", c.name)
				_ = c.conn.Close()
			} else {
				h.mu.Unlock()
			}

		case msg := <-h.broadcast:
			h.mu.RLock()
			for c := range h.clients {
				c.writer.WriteString(msg + "\n")
				c.writer.Flush()
			}
			h.mu.RUnlock()
		}
	}
}

// handle 陪着一个 client 聊：先要名字，然后一直读它发来的行，广播出去。
// 读不到了（断开）就走 unregister。
func (h *hub) handle(c *client) {
	defer func() { h.unregister <- c }()

	c.writer.WriteString("请输入你的昵称：")
	c.writer.Flush()
	name, err := bufio.NewReader(c.conn).ReadString('\n')
	if err != nil {
		return
	}
	c.name = strings.TrimSpace(name)
	if c.name == "" {
		c.name = "匿名"
	}
	h.register <- c

	// 连接设个读超时，idle 太久就踢，免得半开连接占着。
	_ = c.conn.SetReadDeadline(time.Now().Add(5 * time.Minute))

	reader := bufio.NewReader(c.conn)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		text := strings.TrimSpace(line)
		if text == "" {
			continue
		}
		if text == "/quit" {
			c.writer.WriteString("再见。\n")
			c.writer.Flush()
			return
		}
		_ = c.conn.SetReadDeadline(time.Now().Add(5 * time.Minute))
		h.broadcast <- fmt.Sprintf("%s：%s", c.name, text)
	}
}
