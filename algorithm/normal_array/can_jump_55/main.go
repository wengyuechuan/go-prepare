package main

func canJump(nums []int) bool {
	maxPos := 0
	for i := 0; i < len(nums); i++ {
		if i > maxPos {
			return false
		}
		maxPos = max(maxPos, i+nums[i])
	}

	return true
}

func main() {

}
