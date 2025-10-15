package main

func trap(height []int) int {
	maxH := sliceMax(height)
	res := 0

	var left, right int
	for i := 1; i < maxH+1; i++ {
		// 首先确认第一个 left的位置，然后开始遍历right
		for left = 0; left < len(height); left++ {
			if height[left] >= i {
				break
			}
		}
		if left == len(height) {
			break
		}

		for right = left + 1; right < len(height); right++ {
			if height[right] >= i {
				res += right - left - 1
				left = right
			}
		}
	}

	return res
}

func sliceMax(height []int) int {
	maxH := height[0]

	for i := 0; i < len(height); i++ {
		if height[i] > maxH {
			maxH = height[i]
		}
	}
	return maxH
}

func main() {

}
