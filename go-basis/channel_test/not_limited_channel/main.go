package main

import (
	"fmt"
	"sync"
)

type UnlimitedChan struct {
	mu     sync.Mutex
	cond   *sync.Cond
	buffer []interface{}
	closed bool
}

func NewUnlimitedChan() *UnlimitedChan {
	uc := &UnlimitedChan{}
	uc.cond = sync.NewCond(&uc.mu)
	return uc
}

func (uc *UnlimitedChan) Send(data interface{}) {
	uc.mu.Lock()
	defer uc.mu.Unlock() // 释放锁

	if uc.closed {
		panic("send on closed UnlimitedChan")
	}

	uc.buffer = append(uc.buffer, data)
	uc.cond.Signal() // 唤醒一个等待的接收
}

func (uc *UnlimitedChan) Recv() (interface{}, bool) {
	uc.mu.Lock()
	defer uc.mu.Unlock()

	// 如果缓冲区为空，或者已经关闭了
	if len(uc.buffer) == 0 && !uc.closed {
		uc.cond.Wait() // 释放锁并且等待，被唤醒的时候重新获取锁
	}

	// 若已关闭且缓冲区为空，返回零值和false
	if len(uc.buffer) == 0 && uc.closed {
		return nil, false
	}

	data := uc.buffer[0]
	uc.buffer = uc.buffer[1:]

	return data, true
}

func (uc *UnlimitedChan) Close() {
	uc.mu.Lock()
	defer uc.mu.Unlock()

	if uc.closed {
		return
	}

	uc.closed = true
	uc.cond.Broadcast() // 广播
}

// Chan 返回可迭代的channel，支持range迭代
func (uc *UnlimitedChan) Chan() <-chan interface{} {
	ch := make(chan interface{})

	go func() {
		for {
			data, ok := uc.Recv()
			if !ok {
				close(ch)
				return
			}
			ch <- data
		}
	}()

	return ch
}

func main() {
	uc := NewUnlimitedChan()
	go func() {
		defer uc.Close()
		for i := 0; i < 1000; i++ {
			uc.Send(i)
		}
	}()

	for data := range uc.Chan() {
		fmt.Println(data)
	}
}
