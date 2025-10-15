package main

func jump(nums []int) int {
	end := 0    // 每次可以跳到的最大边界
	maxPos := 0 // 可以到达的最远位置
	steps := 0  // 步数

	for i := 0; i < len(nums)-1; i++ {
		maxPos = max(maxPos, i+nums[i])
		if i == end { // 此时到达了边界
			end = maxPos
			steps++
		}
	}
	return steps
}

func main() {

}
