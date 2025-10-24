package main

func subarraySum(nums []int, k int) int {
	count, pre := 0, 0
	prefixSum := make(map[int]int)
	prefixSum[0] = 1

	for i := 0; i < len(nums); i++ {
		pre += nums[i]
		if _, ok := prefixSum[pre-k]; ok {
			count += prefixSum[pre-k]
		}
		prefixSum[pre] += 1
	}

	return count
}

func main() {

}
