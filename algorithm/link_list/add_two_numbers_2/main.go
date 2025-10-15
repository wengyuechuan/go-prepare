package main

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	carry := 0
	dummy := &ListNode{} // 虚拟头节点
	current := dummy

	// 处理两个链表都有节点的情况
	for l1 != nil || l2 != nil {
		sum := carry
		
		if l1 != nil {
			sum += l1.Val
			l1 = l1.Next
		}
		if l2 != nil {
			sum += l2.Val
			l2 = l2.Next
		}
		
		// 计算当前位的值和进位
		current.Next = &ListNode{Val: sum % 10}
		current = current.Next
		carry = sum / 10
	}
	
	// 处理最后的进位
	if carry > 0 {
		current.Next = &ListNode{Val: carry}
	}
	
	return dummy.Next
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
	fmt.Println("=== 测试两数相加 ===")
	
	// 测试用例1: 正常相加
	fmt.Println("\n测试用例1:")
	list1 := createList([]int{2, 4, 3}) // 342
	list2 := createList([]int{5, 6, 4}) // 465
	
	fmt.Print("链表1: ")
	printList(list1)
	fmt.Print("链表2: ")
	printList(list2)
	
	result1 := addTwoNumbers(list1, list2)
	fmt.Print("相加结果: ")
	printList(result1)
	
	// 测试用例2: 有进位
	fmt.Println("\n测试用例2:")
	list3 := createList([]int{9, 9, 9}) // 999
	list4 := createList([]int{1})       // 1
	
	fmt.Print("链表1: ")
	printList(list3)
	fmt.Print("链表2: ")
	printList(list4)
	
	result2 := addTwoNumbers(list3, list4)
	fmt.Print("相加结果: ")
	printList(result2)
	
	// 测试用例3: 不同长度
	fmt.Println("\n测试用例3:")
	list5 := createList([]int{1, 2, 3}) // 321
	list6 := createList([]int{4, 5})    // 54
	
	fmt.Print("链表1: ")
	printList(list5)
	fmt.Print("链表2: ")
	printList(list6)
	
	result3 := addTwoNumbers(list5, list6)
	fmt.Print("相加结果: ")
	printList(result3)
	
	// 测试用例4: 空链表
	fmt.Println("\n测试用例4:")
	var list7 *ListNode = nil
	list8 := createList([]int{1, 2, 3})
	
	fmt.Print("链表1: ")
	printList(list7)
	fmt.Print("链表2: ")
	printList(list8)
	
	result4 := addTwoNumbers(list7, list8)
	fmt.Print("相加结果: ")
	printList(result4)
	
	// 测试用例5: 两个空链表
	fmt.Println("\n测试用例5:")
	var list9 *ListNode = nil
	var list10 *ListNode = nil
	
	fmt.Print("链表1: ")
	printList(list9)
	fmt.Print("链表2: ")
	printList(list10)
	
	result5 := addTwoNumbers(list9, list10)
	fmt.Print("相加结果: ")
	printList(result5)
}
