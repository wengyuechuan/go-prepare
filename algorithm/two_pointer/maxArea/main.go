package main

func area(x1, x2, height1, height2 int) int {
	return (x2 - x1) * min(height1, height2)
}

func maxArea(height []int) int {
	mArea := 0
	for i, j := 0, len(height)-1; i < j; {
		nArea := area(i, j, height[i], height[j])

		if nArea > mArea {
			mArea = nArea
		}

		if height[i] < height[j] {
			i++
		} else {
			j--
		}
	}

	return mArea
}

func main() {

}
