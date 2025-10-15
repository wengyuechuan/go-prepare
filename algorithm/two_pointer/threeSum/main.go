package main

import "slices"

func threeSum(nums []int) [][]int {
	slices.Sort(nums) // 先排序
	var res [][]int

	for i := 0; i < len(nums); i++ {
		if i > 0 && nums[i-1] == nums[i] {
			continue
		}
		left := i + 1
		right := len(nums) - 1

		targetNum := 0 - nums[i]

		for left < right {
			curResult := nums[left] + nums[right]

			if curResult < targetNum {
				left++
			} else if curResult > targetNum {
				right--
			} else {
				res = append(res, []int{nums[i], nums[left], nums[right]})
				left++
				for left < right && nums[left] == nums[left-1] {
					left++
				}
				right--
				for left < right && nums[right] == nums[right+1] {
					right--
				}
			}
		}
	}
	return res
}

func main() {

}
