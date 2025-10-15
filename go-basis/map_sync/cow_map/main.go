package main

import "sync/atomic"

type CoMap struct {
	m atomic.Pointer[map[string]int]
}

func NewCoMap() *CoMap {
	m := make(map[string]int)
	cow := &CoMap{}
	cow.m.Store(&m) // 原子存入
	return cow
}

func (c *CoMap) Get(key string) (int, bool) {
	m := c.m.Load() // 返回指针
	val, ok := (*m)[key]

	return val, ok
}

func (c *CoMap) Set(key string, value int) {
	oldMap := c.m.Load()
	newMap := make(map[string]int, len(*oldMap)+1)

	for k, v := range *oldMap {
		newMap[k] = v
	}
	newMap[key] = value

	c.m.Store(&newMap)
}

func main() {

}
