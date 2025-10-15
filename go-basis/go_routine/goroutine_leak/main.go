package main

import (
	"fmt"
	"time"
)

func worker(ch chan int) {
	val := <-ch // 从channel接收数据，但无数据发送
	fmt.Println("Received:", val)
}

func main() {
	ch := make(chan int)
	go worker(ch)
	// 未向ch发送数据，worker永久阻塞
	time.Sleep(time.Second)
}
