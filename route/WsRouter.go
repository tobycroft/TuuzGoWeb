package route

import (
	"github.com/bytedance/sonic"
	Net "main.go/tuuz/Net"
)

func MainWsRouter() {
	for c := range Net.WsServer_ReadChannel {
		nd, err := sonic.Get(c.Message, "route")
		if err != nil {
			continue
		}
		r, err := nd.String()
		if err != nil {
			continue
		}
		switch r {
		case "login":
			// 登录逻辑由业务自行实现
		default:
			c.Send(c.Type, c.Message)
		}
	}
}
