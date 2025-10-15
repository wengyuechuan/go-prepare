package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan int)

	// 启动一个协程，2秒后向通道发送数据
	go func() {
		time.Sleep(5 * time.Second)
		ch <- 42 // 发送数据到通道
	}()

	fmt.Println("等待通道数据...")
	input := <-ch // 此处会阻塞，直到通道有数据
	fmt.Printf("接收到数据: %d\n", input)
}
