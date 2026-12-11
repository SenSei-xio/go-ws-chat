package main

// 验收客户端：连上 WS，发一条，收三条（上线广播 / 自己的 echo / 别人的消息）
import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/coder/websocket"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("用法: testclient <token> <名字>")
		os.Exit(1)
	}
	token, name := os.Args[1], os.Args[2]
	url := "ws://127.0.0.1:19300/ws?token=" + token

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	c, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		fmt.Println("连接失败:", err)
		os.Exit(1)
	}
	defer c.Close(websocket.StatusNormalClosure, "")
	fmt.Printf("[%s] 已连接\n", name)

	go func() {
		for {
			_, data, err := c.Read(ctx)
			if err != nil {
				return
			}
			fmt.Printf("[%s] 收到: %s\n", name, string(data))
		}
	}()

	time.Sleep(1 * time.Second)
	msg := fmt.Sprintf("%s 来了", name)
	fmt.Printf("[%s] 发送: %s\n", name, msg)
	if err := c.Write(ctx, websocket.MessageText, []byte(msg)); err != nil {
		fmt.Println("发送失败:", err)
	}
	time.Sleep(2 * time.Second)
}
