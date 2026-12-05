package Net

import (
	"log"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"main.go/config/app_conf"
)

const (
	// MaxWebSocketMessageSize 是单条消息上限。gorilla 默认 read limit 为 0（无限制），
	// 一条超大消息就会被完整读进堆内存，足以打爆进程。
	MaxWebSocketMessageSize = 1 << 20 // 1 MiB
	// MaxWebSocketConnections 限制同时在线连接数，避免 fd / goroutine 无限增长。
	MaxWebSocketConnections = 10000

	wsPongWait   = 60 * time.Second
	wsPingPeriod = 30 * time.Second
	wsWriteWait  = 10 * time.Second
)

var wsConnCount int64

func acquireWSConnection() bool {
	for {
		cur := atomic.LoadInt64(&wsConnCount)
		if cur >= MaxWebSocketConnections {
			return false
		}
		if atomic.CompareAndSwapInt64(&wsConnCount, cur, cur+1) {
			return true
		}
	}
}

type WsData struct {
	Conn    *websocket.Conn
	Type    int
	Message []byte
	Status  bool

	server *WsServer
}

// Send 把消息投递回产生这条数据的那条连接。
// 旧版本用包级全局写通道，所有连接的写协程都在抢同一个通道，消息会被写到别的连接上。
func (d WsData) Send(typ int, message []byte) bool {
	if d.server == nil {
		return false
	}
	return d.server.Send(typ, message)
}

// WsServer_ReadChannel 汇总所有连接收到的消息，由路由协程统一消费。
// 写方向是每连接独立通道，读方向保留单一入口以便路由分发。
var WsServer_ReadChannel = make(chan WsData, 1024)

type WsServer struct {
	WsConfig *WsConfig
	url      string
	err      error
	Conn     *websocket.Conn

	write   chan WsData
	closeCh chan struct{}
	once    sync.Once
}

type WsConfig struct {
	PingReplyDelayInMs uint
	PongReplyDelayInMs uint
}

func (ws *WsServer) NewServer(w http.ResponseWriter, r *http.Request, responseHeader http.Header) {
	if ws.WsConfig == nil {
		ws.WsConfig = &WsConfig{PingReplyDelayInMs: 10}
	}

	if !acquireWSConnection() {
		http.Error(w, "too many websocket connections", http.StatusServiceUnavailable)
		return
	}
	defer atomic.AddInt64(&wsConnCount, -1)

	upd := websocket.Upgrader{
		EnableCompression: false,
		CheckOrigin:       checkOrigin,
	}

	ws.write = make(chan WsData, 64)
	ws.closeCh = make(chan struct{})

	ws.Conn, ws.err = upd.Upgrade(w, r, responseHeader)
	if ws.err != nil {
		return
	}

	// 限制单帧大小，并设置读超时；收到 pong 时续期。没有读超时的连接可以无限期挂着。
	ws.Conn.SetReadLimit(MaxWebSocketMessageSize)
	_ = ws.Conn.SetReadDeadline(time.Now().Add(wsPongWait))
	ws.Conn.SetPongHandler(func(string) error {
		return ws.Conn.SetReadDeadline(time.Now().Add(wsPongWait))
	})

	go ws.send_data()
	go ws.keepAlive()
	defer ws.shutdown()

	for {
		typ, message, err := ws.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				log.Println("server-read-error:", err)
			}
			return
		}

		switch typ {
		case websocket.TextMessage, websocket.BinaryMessage:
			ws.deliverRead(typ, message)

		case websocket.PingMessage:
			// 控制帧直接回，不进发送队列；WriteControl 允许与 WriteMessage 并发调用。
			_ = ws.Conn.WriteControl(websocket.PongMessage, []byte("pong"), time.Now().Add(wsWriteWait))

		case websocket.PongMessage:
			// PongHandler 已经续期读超时。旧实现收到 pong 又发 ping，
			// 客户端回 pong 再触发 ping，形成无限控制帧风暴。
		}
	}
}

// keepAlive 定期发 ping。读超时由 PongHandler 在收到 pong 后续期，
// 因此不响应 ping 的客户端会在 wsPongWait 后被 gorilla 断开。
func (ws *WsServer) keepAlive() {
	ticker := time.NewTicker(wsPingPeriod)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			if err := ws.Conn.WriteControl(websocket.PingMessage, []byte("ping"), time.Now().Add(wsWriteWait)); err != nil {
				return
			}
		case <-ws.closeCh:
			return
		}
	}
}

// Send 把消息放进本连接的发送队列。队列满时直接丢弃，避免一个慢连接拖住路由协程。
func (ws *WsServer) Send(typ int, message []byte) bool {
	select {
	case ws.write <- WsData{Conn: ws.Conn, Type: typ, Message: message}:
		return true
	default:
		log.Println("ws-send-buffer-full, dropped message for", ws.Conn.RemoteAddr())
		return false
	}
}

func (ws *WsServer) deliverRead(typ int, message []byte) {
	d := WsData{Conn: ws.Conn, Type: typ, Message: message, Status: true, server: ws}
	select {
	case WsServer_ReadChannel <- d:
	default:
		log.Println("ws-read-buffer-full, dropped message from", ws.Conn.RemoteAddr())
	}
}

func (ws *WsServer) shutdown() {
	ws.once.Do(func() { close(ws.closeCh) })
	ws.Conn.Close()
}

// send_data 是本连接唯一的写协程。gorilla/websocket 不允许并发写，
// 所以控制帧和数据帧都必须走这里。
func (ws *WsServer) send_data() {
	for {
		select {
		case d := <-ws.write:
			if err := ws.Conn.WriteMessage(d.Type, d.Message); err != nil {
				log.Println("server-send-error:", err)
				return
			}
		case <-ws.closeCh:
			return
		}
	}
}

// checkOrigin 校验握手请求的 Origin。返回 true 表示允许任意来源，
// 会让站点暴露在跨站 WebSocket 劫持之下，因此只放行白名单内的来源。
func checkOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		// 非浏览器客户端不发 Origin，不属于跨站场景
		return true
	}
	for _, allowed := range app_conf.AllowOrigins {
		if strings.EqualFold(allowed, origin) {
			return true
		}
	}
	return false
}
