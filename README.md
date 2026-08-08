# go-tcpchat

入门练手的 TCP 聊天室。纯 Go 标准库，没用任何第三方包。

一个服务端进程管所有连接：谁进来、谁说话、谁走了，都会广播给房间里其他人。

## 跑起来

```powershell
# 服务端，默认监听 :9000
go run .

# 想换端口
go run . -addr :9001
```

## 连进来聊天

不用装额外东西，系统自带的就能连：

```powershell
# Windows 没 telnet 的话，用 Go 自带的客户端
go run client.go -name 小明

# 或者系统 telnet（Win10 要在「启用或关闭 Windows 功能」里勾上 Telnet 客户端）
telnet 127.0.0.1 9000
```

连上后先让你输昵称，之后每行就是一条消息，回车发出去。
输入 `/quit` 退出。房间其他人会看到「xxx 离开了聊天室」。

## 设计上怎么做的

- **hub 单循环**：所有上下线、广播都走一个 goroutine 的事件循环（register/unregister/broadcast 三个 channel）。这样不会出现两个 goroutine 同时写一个连接导致消息串行的乱子。
- **每个连接一个读 goroutine**：`handle` 陪着客户端一直读，读不到就走注销。
- **广播是异步的**：hub 收到消息塞进 broadcast channel，循环里统一推给所有在线 client 并 flush。
- **空闲踢人**：连接 5 分钟没动静就断开，避免半开连接占着资源。

## 没做的事（练手够用，真上线要补）

- 没鉴权：谁都能连
- 没私聊：现在只有广播
- 没历史消息：后进来的人看不到之前的
- 单 hub 单进程：想支持多机得加 Redis pub/sub 之类的中间层
- 消息没长度上限：恶意客户端发超长行会占内存，真实场景要加 reader 缓冲上限

## 测试

```powershell
go test ./...
```

hub 的注册/广播/注销逻辑用手写的内存版 `net.Conn` 测，不依赖真实网络。