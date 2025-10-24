package main

import "fmt"

func findAnagrams(s string, p string) []int {
	sLen, pLen := len(s), len(p)

	if sLen < pLen {
		return []int{}
	}

	res := make([]int, 0)
	window, needMatch := make(map[byte]int), make(map[byte]int)

	left, right := 0, 0
	match := 0

	for _, c := range p {
		needMatch[byte(c)]++
	}

	for right < sLen {
		c := s[right]
		right++
		if needMatch[c] != 0 {
			window[c]++
			if needMatch[c] == window[c] { // 如果此时数量相等
				match++
			}
		}

		if right-left == pLen {
			if match == len(needMatch) {
				res = append(res, left)
			}
			l := s[left]
			left++ // left向右侧移动

			if needMatch[l] > 0 {
				if needMatch[l] == window[l] {
					match--
				}
				window[l]--
			}
		}

	}
	return res
}

func main() {
	fmt.Println(findAnagrams("baa", "aa"))
}
