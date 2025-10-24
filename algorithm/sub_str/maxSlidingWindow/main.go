package main

func maxSlidingWindow(nums []int, k int) []int {
	var q []int

	push := func(num int) {
		for len(q) > 0 && q[len(q)-1] < num {
			q = q[:len(q)-1] // 弹出队列最后一个元素
		}
		q = append(q, num) // 此时可以放入队列
	}

	pop := func(num int) {
		if len(q) > 0 && q[0] == num {
			q = q[1:]
		}
	}

	var res []int

	// 初始化优先级队列
	for i := 0; i < k; i++ {
		push(nums[i])
	}

	res = append(res, q[0])

	for j := k; j < len(nums); j++ {
		push(nums[j])
		pop(nums[j-k])
		res = append(res, q[0]) // 记录当前最大值
	}

	return res
}

func main() {

}
