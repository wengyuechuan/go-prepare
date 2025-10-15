package main

import (
	"context"
	"fmt"
)

func main() {
	// 创建空的根上下文（两种方式均可）
	emptyCtx1 := context.Background()
	// 定义自定义类型作为key（推荐做法，避免key冲突）
	type ctxKey string
	const (
		userIDKey    ctxKey = "user_id"
		requestIDKey ctxKey = "request_id"
	)

	// 给空上下文添加value，生成派生上下文
	ctxWithUser := context.WithValue(emptyCtx1, userIDKey, "u12345")

	// 可以基于已带值的上下文继续添加新值
	ctxWithMore := context.WithValue(ctxWithUser, requestIDKey, "req-67890")

	// 从上下文中获取值
	if userID, ok := ctxWithMore.Value(userIDKey).(string); ok {
		fmt.Println("用户ID:", userID) // 输出: 用户ID: u12345
	}

	if reqID, ok := ctxWithMore.Value(requestIDKey).(string); ok {
		fmt.Println("请求ID:", reqID) // 输出: 请求ID: req-67890
	}

	// 原始空上下文依然没有值
	if val := emptyCtx1.Value(userIDKey); val == nil {
		fmt.Println("原始空上下文不包含userID")
	}
}
