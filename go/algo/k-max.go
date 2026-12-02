package algo

import "math/rand/v2"

// findKthLargest 返回 nums 中第 k 大的元素（k 从 1 开始）。
// 快速选择：随机 pivot + 三路分组（lt / eq / gt），期望时间 O(n)，空间 O(n)。
// 不修改 nums。
func findKthLargest(nums []int, k int) int {
	target := len(nums) - k // 升序下标
	base := nums[rand.IntN(len(nums))]

	var lt, eq, gt []int
	for _, v := range nums {
		switch {
		case v < base:
			lt = append(lt, v)
		case v > base:
			gt = append(gt, v)
		default:
			eq = append(eq, v)
		}
	}

	switch {
	case target < len(lt): // 答案在 lt：比它大的有 gt + eq
		return findKthLargest(lt, k-len(gt)-len(eq))
	case target < len(lt)+len(eq): // 答案在 eq
		return base
	default: // 答案在 gt：gt 就是最大的那批，k 不变
		return findKthLargest(gt, k)
	}
}
