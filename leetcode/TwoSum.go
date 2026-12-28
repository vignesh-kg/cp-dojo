//go:build ignore

package main

import (
	"fmt"
)

func main() {
	fmt.Println(twoSum([]int{2, 7, 11, 15}, 22))
}

func twoSum(nums []int, target int) []int {
	seen := make(map[int]int, len(nums))
	for i, num := range nums {
		complement := target - num
		if index, exist := seen[complement]; exist {
			return []int{index, i}
		}
		seen[num] = i
	}
	return []int{-1, -1}
}
