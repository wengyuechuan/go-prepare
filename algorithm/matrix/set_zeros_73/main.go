package main

func setZeroes(matrix [][]int) {
	if len(matrix) == 0 {
		return
	}
	xFlagMatrix := make([]bool, len(matrix))
	yFlagMatrix := make([]bool, len(matrix[0]))
	// 遍历然后进行标记
	for i := 0; i < len(matrix); i++ {
		for j := 0; j < len(matrix[0]); j++ {
			if matrix[i][j] == 0 {
				xFlagMatrix[i] = true
				yFlagMatrix[j] = true
			}
		}
	}

	for i := 0; i < len(matrix); i++ {
		for j := 0; j < len(matrix[0]); j++ {
			if xFlagMatrix[i] || yFlagMatrix[j] {
				matrix[i][j] = 0
			}
		}
	}
}
func main() {

}
