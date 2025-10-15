package main

import (
	"fmt"
	"sync"
)

func square(wg *sync.WaitGroup, ch chan int, x int) {
	defer wg.Done() // 使用defer确保无论函数如何退出都会调用Done()
	ch <- x * x
}

func main() {
	ch := make(chan int)
	wg := &sync.WaitGroup{}
	result := 0

	// 启动3个协程计算平方
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go square(wg, ch, i+1) // 计算1、2、3的平方
	}

	// 单独启动一个协程等待所有计算完成后关闭通道
	go func() {
		wg.Wait()
		close(ch) // 关闭通道，通知接收方所有数据已发送
	}()

	// 使用for range接收通道数据，直到通道关闭
	for num := range ch {
		result += num
	}

	fmt.Println(result) // 输出14 (1+4+9)
}
