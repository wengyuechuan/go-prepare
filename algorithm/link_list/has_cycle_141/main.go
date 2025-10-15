package main

type ListNode struct {
	Val  int
	Next *ListNode
}

func hasCycle(head *ListNode) bool {
	hasMap := make(map[*ListNode]bool) // 创建哈希map

	h := head

	for h != nil {
		if hasMap[h] { // 此时存在则有环
			return true
		}
		hasMap[h] = true
		h = h.Next
	}

	return false
}

func main() {

}
