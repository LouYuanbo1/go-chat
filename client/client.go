package main

import (
	"bufio"
	"context"
	"log"
	"net/url"
	"os"
	"os/signal"

	"github.com/coder/websocket"
)

func main() {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	scanner := bufio.NewScanner(os.Stdin)
	log.Print("请输入用户名: ")
	scanner.Scan()
	username := scanner.Text()

	params := url.Values{}
	params.Set("username", username)
	u := url.URL{Scheme: "ws", Host: "localhost:8080", Path: "/ws", RawQuery: params.Encode()}
	log.Printf("连接到 %s", u.String())

	conn, _, err := websocket.Dial(context.Background(), u.String(), nil)
	if err != nil {
		log.Fatal("连接失败:", err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "")

	ctx := context.Background()
	ctxWithCancel, cancel := context.WithCancel(ctx)

	go func(ctx context.Context) {
		for {
			select {
			case <-ctx.Done():
				log.Println("上下文取消")
				return
			default:
				var message []byte
				_, message, err := conn.Read(ctx)
				if err != nil {
					log.Println("读取失败:", err)
					return
				}
				log.Printf("\n收到: %s", message)
				log.Print("请输入消息（私聊格式: @用户名: 消息，输入 exit 退出）: ")
			}
		}
	}(ctxWithCancel)

	log.Println("请输入消息（私聊格式: @用户名: 消息，输入 exit 退出）:")

	go func(ctx context.Context) {
		for {
			select {
			case <-ctx.Done():
				log.Println("上下文取消")
				return
			default:
				log.Print("> ")
				if scanner.Scan() {
					input := scanner.Text()
					if input == "exit" {
						cancel()
						return
					}
					err = conn.Write(ctx, websocket.MessageText, []byte(input))
					if err != nil {
						log.Println("发送失败:", err)
						return
					}
				}
			}
		}
	}(ctxWithCancel)

	<-interrupt
	cancel()
}
