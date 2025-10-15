package main

import "slices"

func groupAnagrams(strs []string) [][]string {
	strsMap := make(map[string][]int)

	for i := 0; i < len(strs); i++ {
		now := []byte(strs[i])
		// 对字母进行排序
		slices.Sort(now)
		_, ok := strsMap[string(now)]
		if !ok {
			strsMap[string(now)] = make([]int, 0)
			strsMap[string(now)] = append(strsMap[string(now)], i)
		} else {
			strsMap[string(now)] = append(strsMap[string(now)], i)
		}
	}
	res := make([][]string, 0)
	for _, v := range strsMap {
		nowSlice := make([]string, 0)
		for _, val := range v {
			nowSlice = append(nowSlice, strs[val])
		}
		res = append(res, nowSlice)
	}
	return res
}

func main() {

}
