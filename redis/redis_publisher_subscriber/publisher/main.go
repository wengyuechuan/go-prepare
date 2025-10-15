package main

import (
	"bufio"
	"context"
	"fmt"
	"go-prepare/redis/enter"
	"os"
)

const (
	channelName = "test_go_redis_channel"
)

func main() {
	// 初始化Redis连接
	enter.Init()
	rdb := enter.RDB
	defer func() {
		// 确保程序退出时关闭Redis连接
		if err := rdb.Close(); err != nil {
			fmt.Printf("关闭Redis连接失败: %v\n", err)
		}
	}()

	ctx := context.Background()
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Redis发布端已启动（输入 'exit' 退出）")

	for {
		fmt.Print("请输入要发布的内容: ")
		// 读取一行输入
		if !scanner.Scan() {
			// 处理输入错误
			if err := scanner.Err(); err != nil {
				fmt.Printf("读取输入失败: %v\n", err)
			}
			break
		}

		content := scanner.Text()
		// 检查退出命令
		if content == "exit" {
			fmt.Println("正在退出...")
			break
		}

		// 发布消息到指定频道
		result, err := rdb.Publish(ctx, channelName, content).Result()
		if err != nil {
			fmt.Printf("发布消息失败: %v\n", err)
			continue
		}

		// 打印发布结果（result表示当前订阅该频道的客户端数量）
		fmt.Printf("消息发布成功，当前订阅者数量: %d\n", result)
	}

	fmt.Println("发布端已退出")
}
