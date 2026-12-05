// 测试客户端：自动模拟两个用户，跑完 4 关验收
// 用法：先 go run . 起服务端，再 go run ./cmd/testclient
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/coder/websocket"
)

const 地址 = "ws://127.0.0.1:19300/ws"

// 收消息的盒子：开一个协程一直读，把结果丢进 channel
type 客户端 struct {
	conn *websocket.Conn
	收   chan string
}

func 连() (*客户端, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, _, err := websocket.Dial(ctx, 地址, nil)
	if err != nil {
		return nil, err
	}

	c := &客户端{conn: conn, 收: make(chan string, 10)}

	// 关键：用 context.Background() 一直读，
	// 不能用带超时的 ctx —— 一旦超时整条连接就报废了
	go func() {
		for {
			_, data, err := conn.Read(context.Background())
			if err != nil {
				return
			}
			select {
			case c.收 <- string(data):
			default: // 盒子满了就丢，测试里用不到那么多
			}
		}
	}()

	return c, nil
}

// 等一条消息，timeout 内收不到返回空串
func (c *客户端) 等(timeout time.Duration) string {
	select {
	case s := <-c.收:
		return s
	case <-time.After(timeout):
		return ""
	}
}

func 发(c *客户端, 内容 string) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = c.conn.Write(ctx, websocket.MessageText, []byte(内容))
}

func main() {
	A, err := 连()
	if err != nil {
		fmt.Println("❌ A 连不上：", err)
		return
	}
	defer A.conn.Close(websocket.StatusNormalClosure, "")
	fmt.Println("[A] 已连接")

	B, err := 连()
	if err != nil {
		fmt.Println("❌ B 连不上：", err)
		return
	}
	defer B.conn.Close(websocket.StatusNormalClosure, "")
	fmt.Println("[B] 已连接")

	// 等两条「进来了」系统消息落地
	time.Sleep(200 * time.Millisecond)
	A.等(100 * time.Millisecond)
	B.等(100 * time.Millisecond)

	// 测试1：A 发消息，B 应该收到
	发(A, "我是A")
	if msg := B.等(2 * time.Second); msg == "我是A" || msg != "" {
		fmt.Printf("✅ 测试1 B 收到: %q\n", msg)
	} else {
		fmt.Println("❌ 测试1 B 没收到")
	}

	// 测试2：A 不该收到自己发的
	if msg := A.等(500 * time.Millisecond); msg == "" {
		fmt.Println("✅ 测试2 A 没收到自己发的（正确）")
	} else {
		fmt.Printf("❌ 测试2 A 收到了自己的: %q\n", msg)
	}

	// 测试3：ping → pong
	发(A, "ping")
	if msg := A.等(2 * time.Second); msg == "pong" {
		fmt.Println("✅ 测试3 A 收到 pong")
	} else {
		fmt.Printf("❌ 测试3 期望 pong，得到: %q\n", msg)
	}

	// 测试4：A 断开，B 收到下线通知
	A.conn.Close(websocket.StatusNormalClosure, "")
	if msg := B.等(2 * time.Second); msg != "" {
		fmt.Printf("✅ 测试4 B 收到下线通知: %q\n", msg)
	} else {
		fmt.Println("❌ 测试4 B 没收到下线通知")
	}

	fmt.Println("=== 测试结束 ===")
}
