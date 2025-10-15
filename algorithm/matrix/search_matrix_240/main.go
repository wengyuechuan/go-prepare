package main

func searchMatrix(matrix [][]int, target int) bool {
	if len(matrix) == 0 {
		return false
	}

	for x, y := 0, len(matrix[0])-1; x < len(matrix) && y >= 0; {
		if matrix[x][y] == target {
			return true
		} else if matrix[x][y] > target {
			y--
		} else if matrix[x][y] < target {
			x++
		}
	}

	return false
}

func main() {

}
