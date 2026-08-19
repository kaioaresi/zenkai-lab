package main

import "fmt"

func majorityElement(nums []int) int {
	count := make(map[int]int)
	majority := len(nums) / 2

	for _, num := range nums {
		count[num]++

		if count[num] > majority {
			return num
		}
	}

	return -1
}

func main() {

	nums1 := []int{3, 2, 3}
	fmt.Println(majorityElement(nums1))

	nums2 := []int{2, 2, 1, 1, 1, 2, 2}
	fmt.Println(majorityElement(nums2))
}
