package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// 生产者：只归属于生产者WaitGroup
func producer(id int, ch chan int, producerWg *sync.WaitGroup) {
	defer producerWg.Done()
	rand.Seed(time.Now().UnixNano() + int64(id)*1000)

	for i := 0; i < 5; i++ {
		num := rand.Intn(100)
		ch <- num
		fmt.Printf("生产者 %d：发送数据 %d, 缓冲区剩余：%d \n", id, num, cap(ch)-len(ch))
		time.Sleep(time.Millisecond * time.Duration(rand.Intn(200)))
	}
	fmt.Printf("生产者 %d 完成\n", id)
}

// 消费者：只归属于消费者WaitGroup
func consumer(dataCh chan int, resultCh chan float64, consumerWg *sync.WaitGroup) {
	defer consumerWg.Done()
	sum, count := 0, 0

	for num := range dataCh {
		fmt.Printf("消费者消费：%d \n", num)
		sum += num
		count++
		time.Sleep(time.Millisecond * time.Duration(rand.Intn(300)))
	}

	if count > 0 {
		resultCh <- float64(sum) / float64(count)
	} else {
		resultCh <- 0
	}
	fmt.Println("消费者完成")
}

func main() {
	dataCh := make(chan int, 3)
	resultCh := make(chan float64)

	// 两个独立的WaitGroup：彻底分离生产者和消费者的等待逻辑
	var producerWg sync.WaitGroup
	var consumerWg sync.WaitGroup

	// 启动2个生产者（归属于producerWg）
	producerCount := 2
	producerWg.Add(producerCount)
	for i := 0; i < producerCount; i++ {
		go producer(i, dataCh, &producerWg)
	}

	// 专门等待生产者完成，然后关闭dataCh（仅依赖producerWg）
	go func() {
		producerWg.Wait() // 只等生产者，与消费者无关
		close(dataCh)
		fmt.Println("所有生产者完成，关闭dataCh")
	}()

	// 启动1个消费者（归属于consumerWg）
	consumerWg.Add(1)
	go consumer(dataCh, resultCh, &consumerWg)

	// 专门等待消费者完成，然后关闭resultCh（仅依赖consumerWg）
	go func() {
		consumerWg.Wait() // 只等消费者，与生产者无关
		close(resultCh)
		fmt.Println("消费者完成，关闭resultCh")
	}()

	// 主协程安全获取结果
	average := <-resultCh
	fmt.Printf("平均值：%.2f\n", average)
}
