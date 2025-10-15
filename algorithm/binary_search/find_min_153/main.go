package main

/*
大致思路：
左侧有序，则判断左侧的值是否小于当前的最小值，然后在右侧继续搜索，
右侧有序，则判断左侧的值是否小于当前最小值，然后在左侧搜索，直到数组里面没有元素 也就是 l > r
*/
func findMin(nums []int) int {
	length := len(nums)
	l, r := 0, length-1

	minNum := nums[0]
	for l <= r {
		mid := l + (r-l)/2

		if nums[l] <= nums[mid] { // 此时左侧有序
			if nums[l] < minNum {
				minNum = nums[l]
			}
			l = mid + 1
		} else {
			if nums[mid] < minNum {
				minNum = nums[mid]
			}
			r = mid - 1
		}
	}

	return minNum
}

func main() {
}
