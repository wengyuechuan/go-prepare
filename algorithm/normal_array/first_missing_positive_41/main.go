package main

func firstMissingPositive(nums []int) int {
	length := len(nums) // 记录长度

	for i := 0; i < length; i++ {
		for nums[i] > 0 && nums[i] <= length && nums[nums[i]-1] != nums[i] {
			// 满足在指定范围内、并且没有放在正确的位置上，才交换
			// 例如：数值 3 应该放在索引 2 的位置上
			nums[i], nums[nums[i]-1] = nums[nums[i]-1], nums[i]
		}
	}

	// 循环
	for i := 0; i < length; i++ {
		if nums[i] != i+1 {
			return i + 1
		}
	}
	return length + 1
}

func main() {

}
