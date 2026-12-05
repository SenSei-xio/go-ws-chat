package main

// ============================================================
// 【这是「没分层」的样子】—— 看它有多乱
// 现在你的 WS 聊天室基本就是这样：所有东西堆在一个文件里
// ============================================================

import (
	"fmt"
	"net/http"
	"github.com/SenSei-xio/go-ws-chat/handler"
	"github.com/SenSei-xio/go-ws-chat/repository"
)

func main() {
	表 := repository.NewConnTable()

	h := handler.NewHandler(表)

	http.HandleFunc("/ws", h.HandleConn)

	fmt.Println("=== 聊天室已启动 :19300 ===")
	http.ListenAndServe("127.0.0.1:19300", nil)
}
