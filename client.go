//go:build ignore

// 简单 TCP 聊天客户端。用法：go run client.go -addr 127.0.0.1:9000 -name 小明
// 一个 goroutine 收服务器消息，主 goroutine 读 stdin 发出去。输入 /quit 退出。
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:9000", "server address")
	name := flag.String("name", "", "your nickname")
	flag.Parse()

	conn, err := net.Dial("tcp", *addr)
	if err != nil {
		log.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	// 先发昵称（服务器会要）
	if *name != "" {
		fmt.Fprintln(conn, *name)
	}

	// 收消息的 goroutine
	go func() {
		r := bufio.NewReader(conn)
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				fmt.Println("[连接已断开]")
				os.Exit(0)
			}
			fmt.Print(line)
		}
	}()

	// 主线程读 stdin 发
	sc := bufio.NewScanner(os.Stdin)
	fmt.Println("已连接，输入消息回车发送，/quit 退出")
	for sc.Scan() {
		text := strings.TrimSpace(sc.Text())
		if text == "/quit" {
			fmt.Fprintln(conn, "/quit")
			return
		}
		if text == "" {
			continue
		}
		fmt.Fprintln(conn, text)
	}
}
