package main

import "math"

// 参考视频：https://www.bilibili.com/video/BV1ss5xzAEwR/?spm_id_from=333.337.search-card.all.click&vd_source=b7e534bd93c0324ad6556e779ede5f5e
// findMedianSortedArrays 利用插入排序的思想，合并两个数组然后寻找中间位置即可，但是这个规模就是O(m+n)，不符合题目里面所说的O(log(m+n))
/*
需要满足的条件：
num1[i-1] <= nums[j]
num2[j-1] <= num1[i]
*/
func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	m, n := len(nums1), len(nums2)
	if m > n {
		return findMedianSortedArrays(nums2, nums1)
	}

	if m == 0 {
		if n%2 == 1 {
			return float64(nums2[n/2])
		} else {
			return (float64(nums2[n/2-1]) + float64(nums2[n/2])) / 2
		}
	}

	left, right := 0, m
	for left <= right {
		i := (left + right) / 2
		j := (m+n+1)/2 - i

		if j < 0 {
			right = i - 1
			continue
		}
		if j > n {
			left = i + 1
			continue
		}

		left1 := math.MinInt32
		if i > 0 {
			left1 = nums1[i-1]
		}

		right1 := math.MaxInt32
		if i < m {
			right1 = nums1[i]
		}

		left2 := math.MinInt32
		if j > 0 {
			left2 = nums2[j-1]
		}

		right2 := math.MaxInt32
		if j < n {
			right2 = nums2[j]
		}

		if left1 <= right2 && left2 <= right1 {
			if (m+n)%2 == 1 {
				return math.Max(float64(left1), float64(left2))
			} else {
				return (math.Max(float64(left1), float64(left2)) + math.Min(float64(right1), float64(right2))) / 2
			}
		} else if left1 > right2 {
			right = i - 1
		} else {
			left = i + 1
		}
	}

	return 0.0
}

func max(x, y float64) float64 {
	if x > y {
		return x
	}
	return y
}

func min(x, y float64) float64 {
	if x > y {
		return y
	}
	return x
}

func main() {
}
