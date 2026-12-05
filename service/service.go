package service

import (
	"context"
	"github.com/SenSei-xio/go-ws-chat/repository"

	"github.com/coder/websocket"
)

func Broadcast(表 *repository.ConnTable, 发送者 *websocket.Conn, 内容 []byte) {
	for c := range 表.Snapshot() {
		if c == 发送者 {
			continue
		}
		c.Write(context.Background(), websocket.MessageText, 内容)
	}
}
func BroadcastAll(表 *repository.ConnTable, 内容 []byte) {
	for c := range 表.Snapshot() {
		c.Write(context.Background(), websocket.MessageText, 内容)
	}
}
