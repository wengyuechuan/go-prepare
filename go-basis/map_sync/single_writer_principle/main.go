package main

import (
	"fmt"
	"sync"
)

/*
单写者模式，通过通道将所有写操作路由到单个协程
*/

type Request struct {
	Key   string
	Value int
	Resp  chan<- int // 用于返回结果
}

func main() {
	// 单写者协程
	requests := make(chan Request)

	go func() {
		m := make(map[string]int)

		for req := range requests {
			m[req.Key] = req.Value
			if req.Resp != nil {
				req.Resp <- req.Value
			}
		}
	}()

	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			resp := make(chan int)
			requests <- Request{
				Key:   "key",
				Value: id,
				Resp:  resp,
			}

			fmt.Println(<-resp) // 获取写入的结果
		}(i)
	}
	wg.Wait()
}
