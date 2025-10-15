package main

import (
	"fmt"
	"runtime"
)

func main() {
	a := make(map[int][]int)

	for i := 0; i < 10000; i++ {
		a[i] = []int{1, 2, 3, 4, 5}
	}

	runtime.GC()
	printMemStats("After Map Add 100000")
	fmt.Println(len(a))

	for i := 0; i < 10000-1; i++ {
		delete(a, i)
	}

	runtime.GC()
	printMemStats("After Map Delete 9999")
	fmt.Println(len(a))

	for i := 0; i < 10000-1; i++ {
		a[i] = []int{1, 2, 3, 4, 5}
	}

	runtime.GC()
	printMemStats("After Map Add 9999 again")
	fmt.Println(len(a))

	a = nil
	runtime.GC()
	printMemStats("After Map Set nil")
	fmt.Println(len(a))
}

func printMemStats(mag string) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("%v：memory = %vKB, GC Times = %v\n", mag, m.Alloc/1024, m.NumGC)
}
