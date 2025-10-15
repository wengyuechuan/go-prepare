package main

func longestConsecutive(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	numsMap := make(map[int]bool)
	maxLen := 1

	for _, v := range nums {
		numsMap[v] = true
	}

	for k := range numsMap {
		nowLen := 0

		if !numsMap[k-1] {
			nowLen = 1
			k++
			for numsMap[k] {
				nowLen++
				k++
			}
		}
		maxLen = max(maxLen, nowLen)
	}

	return maxLen
}

func main() {

}
