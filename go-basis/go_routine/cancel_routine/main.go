package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func mission(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	count := 0
	for {
		select {
		case <-ctx.Done():
			fmt.Println("任务超时取消")
			return
		default:
			fmt.Println("当前正在运行:", count)
			count++
			time.Sleep(time.Millisecond * 500)
		}
	}
}

func main() {
	ctx, _ := context.WithTimeout(context.Background(), time.Second*3) // 3s超时
	wg := &sync.WaitGroup{}
	wg.Add(1)
	go mission(ctx, wg)

	wg.Wait()
}
