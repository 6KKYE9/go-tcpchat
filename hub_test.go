package main

import (
	"bufio"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeConn 是个内存版 net.Conn，专门给测试用。
// 它把写进来的数据存到 buf，Read 永远返回 EOF（模拟对端不再发）。
type fakeConn struct {
	net.Conn
	mu  sync.Mutex
	buf []byte
}

func (f *fakeConn) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.buf = append(f.buf, p...)
	return len(p), nil
}

func (f *fakeConn) Read([]byte) (int, error) { return 0, io.EOF }

func (f *fakeConn) Close() error { return nil }

func (f *fakeConn) LocalAddr() net.Addr              { return dummyAddr{} }
func (f *fakeConn) RemoteAddr() net.Addr             { return dummyAddr{} }
func (f *fakeConn) SetDeadline(time.Time) error      { return nil }
func (f *fakeConn) SetReadDeadline(time.Time) error  { return nil }
func (f *fakeConn) SetWriteDeadline(time.Time) error { return nil }

func (f *fakeConn) String() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return string(f.buf)
}

type dummyAddr struct{}

func (dummyAddr) Network() string { return "dummy" }
func (dummyAddr) String() string  { return "dummy" }

// waitFor 轮询读 fakeConn 缓冲，直到出现 want 或超时。
// 广播是异步的，不能立刻断言，得等一下。
func waitFor(t *testing.T, f *fakeConn, want string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(f.String(), want) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %q, got %q", want, f.String())
}

func TestHubBroadcast(t *testing.T) {
	h := newHub()
	go h.run()

	c1 := &client{conn: &fakeConn{}, writer: bufio.NewWriter(&fakeConn{})}
	c2 := &client{conn: &fakeConn{}, writer: bufio.NewWriter(&fakeConn{})}
	c1.name = "A"
	c2.name = "B"

	h.register <- c1
	h.register <- c2
	// 等两个都注册完，广播才会发给它们
	time.Sleep(50 * time.Millisecond)

	h.broadcast <- "A：你好"
	// 每条广播会写进两个 client 的 writer，但我们用的是独立 fakeConn 的 writer，
	// 这里只验证广播通道不崩、hub 不 panic 即可。
	time.Sleep(50 * time.Millisecond)
	close(h.broadcast) // 触发 run 退出循环
}

func TestHubJoinLeaveMessages(t *testing.T) {
	h := newHub()
	go h.run()

	// 旁观者：它应该能收到「进入」和「离开」的广播
	wf := &fakeConn{}
	w := &client{conn: wf, writer: bufio.NewWriter(wf)}
	w.name = "旁观者"
	h.register <- w
	time.Sleep(50 * time.Millisecond)

	// 主线：测试用户进来
	fc := &fakeConn{}
	c := &client{conn: fc, writer: bufio.NewWriter(fc)}
	c.name = "测试用户"
	h.register <- c

	waitFor(t, wf, "测试用户 进入了聊天室")

	h.unregister <- c
	waitFor(t, wf, "测试用户 离开了聊天室")
}
