package algo

import (
	"slices"
)

func threeSum(nums []int) [][]int {
	i := 0
	slices.Sort(nums)
	var result [][]int
	for i < len(nums)-2 && nums[i] <= 0 {
		target := 0 - nums[i]
		if i > 0 && nums[i] == nums[i-1] {
			i++
			continue
		}

		j := i + 1
		k := len(nums) - 1
		for j < k {
			sumjk := nums[j] + nums[k]
			switch {
			case sumjk == target:
				result = append(result, []int{nums[i], nums[j], nums[k]})
				for j < k && nums[j] == nums[j+1] {
					j++
				}
				for j < k && nums[k] == nums[k-1] {
					k--
				}
				j++
				k--
			case sumjk < target:
				j++
			default:
				k--
			}
		}
		i++
	}
	return result
}
