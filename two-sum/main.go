package main

import "fmt"

func main() {
	nums := []int{}

	nums = append(nums, 2, 7, 11, 15)
	result := twoSum(nums, 9)
	fmt.Println(result)

	nums2 := []int{}
	nums2 = append(nums2, 3, 2, 4)
	result2 := twoSum(nums2, 6)

	fmt.Println(result2)
}

func twoSum(nums []int, target int) []int {

	for indice, valor := range nums {
		for next_indice := indice + 1; next_indice < len(nums); next_indice++ {
			if valor+nums[next_indice] == target {
				return []int{indice, next_indice}
			}
		}
	}
	return nil
}
