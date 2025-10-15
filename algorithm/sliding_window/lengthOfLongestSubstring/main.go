package main

func lengthOfLongestSubstring(s string) int {
	var subStr []byte

	subMap := make(map[byte]bool)
	longest := 0

	for l, r := 0, 0; r < len(s); r++ {
		char := s[r]                // 保存当前的位置
		for l < r && subMap[char] { // 循环左指针，直到滑动到不存在 char 的状态
			subStr = subStr[1:] // 去掉第一个元素
			delete(subMap, s[l])
			l++
		}
		subMap[char] = true
		subStr = append(subStr, char)

		longest = max(len(subStr), longest)
	}
	return longest
}

func main() {

}
