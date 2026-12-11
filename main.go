package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/SenSei-xio/go-ws-chat/handler"
	"github.com/SenSei-xio/go-ws-chat/repository"
	"github.com/SenSei-xio/go-ws-chat/service"
)

func main() {
	// 生产环境必须从环境变量读，写死在代码里等于把钥匙贴门上
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-only-secret-change-me"
		fmt.Println("[警告] 未设置 JWT_SECRET，使用开发默认值")
	}

	users := repository.NewUserStore()
	表 := repository.NewConnTable()
	stats := repository.NewStats()

	auth := service.NewAuthService(users, secret)
	authH := handler.NewAuthHandler(auth)
	h := handler.NewHandler(表, stats)

	mux := http.NewServeMux()
	mux.HandleFunc("/register", authH.Register)
	mux.HandleFunc("/login", authH.Login)
	mux.HandleFunc("/online", h.OnlineInfo)
	mux.HandleFunc("/ws", authH.AuthMiddleware(h.HandleConn))

	fmt.Println("=== 聊天室 v1.5 已启动 :19300 ===")
	fmt.Println("  POST /register  {\"username\":\"x\",\"password\":\"y\"}")
	fmt.Println("  POST /login     {\"username\":\"x\",\"password\":\"y\"}")
	fmt.Println("  GET  /online")
	fmt.Println("  GET  /ws?token=<jwt>")
	if err := http.ListenAndServe("127.0.0.1:19300", mux); err != nil {
		log.Fatal(err)
	}
}
