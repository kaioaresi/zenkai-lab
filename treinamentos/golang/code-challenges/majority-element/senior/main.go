package main

import (
	"fmt"
	"strconv"
)

func majorityElement(nums []int) int {
	var result uint

	for bit := 0; bit < strconv.IntSize; bit++ {
		count := 0

		for _, num := range nums {
			if (uint(num)>>bit)&1 == 1 {
				count++
			}
		}

		if count > len(nums)/2 {
			result |= 1 << bit
		}
	}

	return int(result)
}

func main() {
	nums1 := []int{3, 2, 3}
	fmt.Println(majorityElement(nums1))

	nums2 := []int{2, 2, 1, 1, 1, 2, 2}
	fmt.Println(majorityElement(nums2))
}
