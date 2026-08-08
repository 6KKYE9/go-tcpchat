package main

import (
	"bufio"
	"flag"
	"log"
	"net"
)

func main() {
	addr := flag.String("addr", ":9000", "listen address")
	flag.Parse()

	h := newHub()
	go h.run()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	log.Printf("聊天室已启动，地址 %s，用 telnet/nc 连进来", *addr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept: %v", err)
			continue
		}
		c := &client{
			conn:   conn,
			writer: bufio.NewWriter(conn),
		}
		go h.handle(c)
	}
}
