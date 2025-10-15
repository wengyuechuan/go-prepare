package main

func twoSum(nums []int, target int) []int {
	numMap := make(map[int][]int)

	for i := 0; i < len(nums); i++ {
		if _, ok := numMap[nums[i]]; !ok {
			numMap[nums[i]] = []int{i}
		} else {
			numMap[nums[i]] = append(numMap[nums[i]], i)
		}
	}

	for i := 0; i < len(nums); i++ {
		need := target - nums[i]
		if _, ok := numMap[need]; ok {
			for _, j := range numMap[need] {
				if j != i {
					return []int{i, j}
				}
			}
		}
	}

	return []int{}
}

func main() {

}
