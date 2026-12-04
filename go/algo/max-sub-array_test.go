package algo

import "testing"

func TestMaxSubArray(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{-2, 1, -3, 4, -1, 2, 1, -5, 4}, 6},
		{[]int{1}, 1},
		{[]int{5, 4, -1, 7, 8}, 23},
		{[]int{-3, -1, -2}, -1},
		{[]int{-1, 3, -1, 3}, 5},
	}
	for _, c := range cases {
		if got := maxSubArray(c.nums); got != c.want {
			t.Errorf("maxSubArray(%v) = %d, want %d", c.nums, got, c.want)
		}
		if got := maxSubArrayDC(c.nums); got != c.want {
			t.Errorf("maxSubArrayDC(%v) = %d, want %d", c.nums, got, c.want)
		}
	}
}
