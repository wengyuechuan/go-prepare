package main

type ListNode struct {
	Val  int
	Next *ListNode
}

func detectCycle(head *ListNode) *ListNode {
	hasMap := make(map[*ListNode]bool) // 创建哈希map

	h := head

	for h != nil {
		if hasMap[h] { // 此时存在则有环
			return h
		}
		hasMap[h] = true
		h = h.Next
	}

	return nil
}

func main() {

}
