package main

import (
	"fmt"
	"time"
)

func main() {
	// 创建两个通道
	ch1 := make(chan int)
	ch2 := make(chan int)

	// 启动一个 goroutine，同时向两个通道发送数据（确保两个通道都就绪）
	go func() {
		time.Sleep(1 * time.Second) // 等待主程序准备就绪
		ch1 <- 100                  // 向通道1发送数据
		ch2 <- 200                  // 向通道2发送数据
	}()

	// 多次执行 select，观察随机选择结果
	fmt.Println("开始测试（共10次）：")
	for i := 0; i < 10; i++ {
		select {
		case num := <-ch1:
			fmt.Printf("第%d次：选择了通道1，值为%d\n", i+1, num)
		case num := <-ch2:
			fmt.Printf("第%d次：选择了通道2，值为%d\n", i+1, num)
		}
		// 重新向通道发送数据，确保下一次 select 时两个通道都就绪
		ch1 <- 100
		ch2 <- 200
	}

	// 关闭通道（可选）
	close(ch1)
	close(ch2)
}
