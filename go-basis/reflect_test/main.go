package main

import (
	"fmt"
	"reflect"
)

type User struct {
	Name  string `json:"name"`  // 可导出字段
	email string `json:"email"` // 不可导出字段
}

func main() {
	user := User{}
	t := reflect.TypeOf(user)

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fmt.Println(field.Tag)
	}
}
