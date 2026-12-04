package algo

func maxSubArray(nums []int) int {
	curMaxEnd := nums[0]
	historyMax := nums[0]

	for i := 1; i < len(nums); i++ {
		curMaxEnd = max(curMaxEnd+nums[i], nums[i])
		historyMax = max(curMaxEnd, historyMax)
	}

	return historyMax
}
