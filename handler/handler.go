package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"github.com/SenSei-xio/go-ws-chat/repository"
	"github.com/SenSei-xio/go-ws-chat/service"
	"time"

	"github.com/coder/websocket"
)

type Handler struct {
	表 *repository.ConnTable
}

func NewHandler(表 *repository.ConnTable) *Handler {
	return &Handler{表: 表}
}
func (h *Handler) HandleConn(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	h.表.Add(c)

	go h.HandleClient(r.RemoteAddr, c)
}

// ── 又是业务，又混着网络，又混着日志 ──
func (h *Handler) HandleClient(名字 string, c *websocket.Conn) {
	defer h.表.Remove(c)
	defer c.Close(websocket.StatusNormalClosure, "")
	defer service.BroadcastAll(h.表, []byte("【系统】"+名字+" 下线了"))

	for {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		_, data, err := c.Read(ctx)
		cancel()
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				fmt.Println("[假死] 踢掉")
			}
			return
		}
		fmt.Printf("[消息] %s\n", string(data))
		if string(data) == "ping" {
			c.Write(context.Background(), websocket.MessageText, []byte("pong"))
			continue
		}
		service.Broadcast(h.表, c, data)
	}
}
