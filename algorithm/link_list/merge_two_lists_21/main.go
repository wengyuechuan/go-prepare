package main

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
	// 处理空链表的情况
	if list1 == nil {
		return list2
	}
	if list2 == nil {
		return list1
	}

	var cur1, cur2 *ListNode = list1, list2

	// 确定头节点
	var head *ListNode
	if cur1.Val <= cur2.Val {
		head = cur1
		cur1 = cur1.Next
	} else {
		head = cur2
		cur2 = cur2.Next
	}

	cur := head

	// 合并两个链表
	for cur1 != nil && cur2 != nil {
		if cur1.Val <= cur2.Val {
			cur.Next = cur1
			cur1 = cur1.Next
		} else {
			cur.Next = cur2
			cur2 = cur2.Next
		}
		cur = cur.Next
	}

	// 处理剩余节点
	if cur1 != nil {
		cur.Next = cur1
	}
	if cur2 != nil {
		cur.Next = cur2
	}

	return head
}

// 创建链表的辅助函数
func createList(values []int) *ListNode {
	if len(values) == 0 {
		return nil
	}

	head := &ListNode{Val: values[0]}
	current := head

	for i := 1; i < len(values); i++ {
		current.Next = &ListNode{Val: values[i]}
		current = current.Next
	}

	return head
}

// 打印链表的辅助函数
func printList(head *ListNode) {
	current := head
	fmt.Print("链表: ")
	for current != nil {
		fmt.Printf("%d", current.Val)
		if current.Next != nil {
			fmt.Print(" -> ")
		}
		current = current.Next
	}
	fmt.Println()
}

func main() {
	fmt.Println("=== 测试合并两个有序链表 ===")

	// 测试用例1: 两个非空链表
	fmt.Println("\n测试用例1:")
	list1 := createList([]int{1, 3, 5})
	list2 := createList([]int{2, 4, 6})

	fmt.Print("链表1: ")
	printList(list1)
	fmt.Print("链表2: ")
	printList(list2)

	result1 := mergeTwoLists(list1, list2)
	fmt.Print("合并结果: ")
	printList(result1)

	// 测试用例2: 一个空链表
	fmt.Println("\n测试用例2:")
	list3 := createList([]int{1, 2, 3})
	var list4 *ListNode = nil

	fmt.Print("链表1: ")
	printList(list3)
	fmt.Print("链表2: ")
	printList(list4)

	result2 := mergeTwoLists(list3, list4)
	fmt.Print("合并结果: ")
	printList(result2)

	// 测试用例3: 两个空链表
	fmt.Println("\n测试用例3:")
	var list5 *ListNode = nil
	var list6 *ListNode = nil

	fmt.Print("链表1: ")
	printList(list5)
	fmt.Print("链表2: ")
	printList(list6)

	result3 := mergeTwoLists(list5, list6)
	fmt.Print("合并结果: ")
	printList(result3)

	// 测试用例4: 不同长度的链表
	fmt.Println("\n测试用例4:")
	list7 := createList([]int{1, 3, 5, 7, 9})
	list8 := createList([]int{2, 4})

	fmt.Print("链表1: ")
	printList(list7)
	fmt.Print("链表2: ")
	printList(list8)

	result4 := mergeTwoLists(list7, list8)
	fmt.Print("合并结果: ")
	printList(result4)

	// 测试用例5: 有重复元素的链表
	fmt.Println("\n测试用例5:")
	list9 := createList([]int{1, 1, 2, 3})
	list10 := createList([]int{1, 2, 2, 4})

	fmt.Print("链表1: ")
	printList(list9)
	fmt.Print("链表2: ")
	printList(list10)

	result5 := mergeTwoLists(list9, list10)
	fmt.Print("合并结果: ")
	printList(result5)
}
