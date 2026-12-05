package Net

import (
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/gorilla/websocket"
	"main.go/config/app_conf"
)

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

	go ws.send_data()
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
			ws.Send(websocket.PongMessage, []byte("pong"))

		case websocket.PongMessage:
			ws.Send(websocket.PingMessage, []byte("ping"))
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
