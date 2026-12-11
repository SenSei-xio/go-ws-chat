package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/SenSei-xio/go-ws-chat/repository"
	"github.com/SenSei-xio/go-ws-chat/service"
	"github.com/coder/websocket"
)

type Handler struct {
	表    *repository.ConnTable
	stats *repository.Stats
}

func NewHandler(表 *repository.ConnTable, stats *repository.Stats) *Handler {
	return &Handler{表: 表, stats: stats}
}

// HandleConn 必须已经过 AuthMiddleware，context 里有 userInfo。
func (h *Handler) HandleConn(w http.ResponseWriter, r *http.Request) {
	u, ok := CurrentUser(r.Context())
	if !ok {
		http.Error(w, "未登录", http.StatusUnauthorized)
		return
	}

	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	h.表.Add(c)
	n := h.stats.Inc()
	fmt.Printf("[在线] %s 进入，当前 %d 人\n", u.Name, n)

	go h.HandleClient(u.Name, c)
}

func (h *Handler) HandleClient(名字 string, c *websocket.Conn) {
	defer h.stats.Dec()
	defer h.表.Remove(c)
	defer c.Close(websocket.StatusNormalClosure, "")
	defer service.BroadcastAll(h.表, []byte("【系统】"+名字+" 下线了"))

	// 上线广播放在 defer 之后、循环之前：这样先广播上线再进读循环
	service.BroadcastAll(h.表, []byte(fmt.Sprintf("【系统】%s 上线了（当前 %d 人）", 名字, h.stats.Online())))

	for {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		_, data, err := c.Read(ctx)
		cancel()
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				fmt.Printf("[假死] %s 心跳超时，踢掉\n", 名字)
			}
			return
		}
		if string(data) == "ping" {
			c.Write(context.Background(), websocket.MessageText, []byte("pong"))
			continue
		}
		fmt.Printf("[消息] %s: %s\n", 名字, string(data))
		service.Broadcast(h.表, c, []byte(名字+": "+string(data)))
	}
}

// OnlineInfo  GET /online -> {"online":n,"peak":m}
func (h *Handler) OnlineInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]int64{
		"online": h.stats.Online(),
		"peak":   h.stats.Peak(),
	})
}
