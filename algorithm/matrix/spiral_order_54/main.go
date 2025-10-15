package main

func spiralOrder(matrix [][]int) []int {
	// 状态机，四个方向，控制上下左右
	res := make([]int, 0)
	if len(matrix) == 0 {
		return res
	}

	if len(matrix) == 1 {
		return matrix[0]
	}
	// 向右的边界
	rightLim := len(matrix[1])
	// 向下的边界
	downLim := len(matrix)
	// 向左的边界
	leftLim := -1
	// 向上的边界
	upLim := 0

	status := 1 // 状态 1 表示当前正在向右移动

	count := 0
	num := rightLim * downLim

	for i, j := 0, 0; count < num; {
		res = append(res, matrix[i][j])
		count++
		switch status {
		case 1:
			if j == rightLim-1 {
				rightLim-- // 此时右边界收缩
				status = 2 // 此时变成向下的模式
				i++
			} else {
				j++
			}
		case 2:
			if i == downLim-1 {
				downLim--  // 下边界收缩
				status = 3 // 此时变成向左的模式
				j--
			} else {
				i++
			}
		case 3:
			if j == leftLim+1 {
				leftLim++  //左边界收缩
				status = 4 // 此时变成向上的模式
				i--
			} else {
				j--
			}
		case 4:
			if i == upLim+1 {
				upLim++
				status = 1
				j++
			} else {
				i--
			}
		}
	}
	return res
}

func main() {

}
