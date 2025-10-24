package main

import (
	"fmt"
	"math"
)

func minWindow(s string, t string) string {
	ori, cnt := make(map[byte]int), make(map[byte]int) // ori 记录 t 中字符的频次， cnt 记录窗口中字符的频次

	for i := 0; i < len(t); i++ {
		ori[t[i]]++
	}

	sLen := len(s)
	resLen := math.MaxInt32

	resL, resR := -1, -1

	check := func() bool { // 判断当前是否可以移动
		for k, v := range ori {
			if cnt[k] < v {
				return false
			}
		}
		return true
	}

	for l, r := 0, 0; r < sLen; r++ {
		cnt[s[r]]++
		for check() && l <= r { // 如果条件满足移动，那么就可以
			tmpLen := r - l + 1 // 计算当前长度
			if tmpLen < resLen {
				resLen = tmpLen
				resL = l
				resR = l + tmpLen
			}

			if _, ok := cnt[s[l]]; ok {
				cnt[s[l]]--
			}

			l++
		}
	}

	if resL == -1 {
		return ""
	}
	return s[resL:resR]
}

func main() {

	fmt.Println(minWindow("ADOBECODEBANC", "ABC"))

}
