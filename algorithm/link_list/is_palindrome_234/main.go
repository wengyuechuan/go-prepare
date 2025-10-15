package main

type ListNode struct {
	Val  int
	Next *ListNode
}

func isPali(lis []int) bool {
	l := 0
	r := len(lis) - 1
	for l < r {
		if lis[l] != lis[r] {
			return false
		}
		l++
		r--
	}
	return true
}

func isPalindrome(head *ListNode) bool {
	cur := head
	lis := make([]int, 0)
	for cur != nil {
		lis = append(lis, cur.Val)
		cur = cur.Next
	}
	return isPali(lis)
}

func main() {

}
