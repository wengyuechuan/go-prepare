package main

import (
	"bufio"
	"context"
	"fmt"
	"github.com/go-redis/redis/v8"
	"go-prepare/redis/enter"
	"os"
	"time"
)

const (
	channelName = "test_go_redis_channel"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	enter.Init()
	rdb := enter.RDB

	sub := rdb.Subscribe(ctx, channelName)

	defer sub.Close() // 退出前关闭订阅

	go func() {
		for {
			select {
			case <-ctx.Done():
				fmt.Println("\n收到退出信号，停止接收消息")
				return
			default:
				msg, err := sub.Receive(ctx)

				if err != nil {
					fmt.Println("接收错误")
					return
				}

				// 类型断言为消息类型
				switch m := msg.(type) {
				case *redis.Message:
					// 打印所需信息
					fmt.Printf("[%s] 收到的消息：%s 所属频道：%s\n",
						time.Now().Format("2006-01-02 15:04:05"),
						m.Payload,
						m.Channel)
				case *redis.Subscription:
					// 处理订阅状态消息（如订阅成功）
					fmt.Printf("订阅状态变更: %s %s %d\n",
						m.Channel, m.Kind, m.Count)
				}
			}
		}
	}()

	fmt.Println("订阅已启动，输入‘quit'退出")
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		if scanner.Text() == "quit" {
			cancel() // 出发上下文取消
			time.Sleep(100 * time.Millisecond)
			break
		}
		fmt.Println("输入 'quit' 退出订阅")
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("读取输入错误: %v \n", err)
	}

	fmt.Println("订阅已经退出")
}
