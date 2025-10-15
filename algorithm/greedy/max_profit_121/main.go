package main

import "math"

func maxProfit(prices []int) int {
	maxPro := 0
	minPrice := math.MaxInt // 最小值
	// 遍历一次，寻找最低的

	for i := 0; i < len(prices); i++ {
		if prices[i] < minPrice {
			minPrice = prices[i]
		} else if prices[i]-minPrice > maxPro {
			maxPro = prices[i] - minPrice
		}
	}

	return maxPro
}

func main() {

}
