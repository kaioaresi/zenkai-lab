package main

import (
	"fmt"
	"math/rand"
)

func majorityElement(nums []int) int {
	n := len(nums)

	for {
		candidate := nums[rand.Intn(n)]
		count := 0

		for _, num := range nums {
			if num == candidate {
				count++
			}
		}

		if count > n/2 {
			return candidate
		}
	}
}

func main() {

	nums1 := []int{3, 2, 3}
	fmt.Println(majorityElement(nums1))

	nums2 := []int{2, 2, 1, 1, 1, 2, 2}
	fmt.Println(majorityElement(nums2))
}
