package algo

import "testing"

func TestLRUCache(t *testing.T) {
	c := Constructor(2)
	c.Put(1, 1)
	c.Put(2, 2)
	if got := c.Get(1); got != 1 {
		t.Fatalf("Get(1) = %d, want 1", got)
	}
	c.Put(3, 3) // 淘汰 2
	if got := c.Get(2); got != -1 {
		t.Fatalf("Get(2) = %d, want -1", got)
	}
	c.Put(4, 4) // 淘汰 1
	if got := c.Get(1); got != -1 {
		t.Fatalf("Get(1) = %d, want -1", got)
	}
	if got := c.Get(3); got != 3 {
		t.Fatalf("Get(3) = %d, want 3", got)
	}
	if got := c.Get(4); got != 4 {
		t.Fatalf("Get(4) = %d, want 4", got)
	}
	c.Put(3, 30) // 更新已有 key
	if got := c.Get(3); got != 30 {
		t.Fatalf("Get(3) = %d, want 30", got)
	}
}

func BenchmarkLRUCache(b *testing.B) {
	const capacity = 3000
	c := Constructor(capacity)
	i := 0
	for b.Loop() {
		c.Put(i%(capacity*2), i)
		c.Get((i * 7) % (capacity * 2))
		i++
	}
}

func TestFindKthLargest(t *testing.T) {
	cases := []struct {
		nums []int
		k    int
		want int
	}{
		{[]int{3, 2, 1, 5, 6, 4}, 2, 5},
		{[]int{3, 2, 3, 1, 2, 4, 5, 5, 6}, 4, 4},
		{[]int{1}, 1, 1},
		{[]int{2, 2, 2, 2}, 3, 2},
		{[]int{-1, -5, 0, 7}, 4, -5},
	}
	for _, c := range cases {
		nums := append([]int(nil), c.nums...)
		if got := findKthLargest(nums, c.k); got != c.want {
			t.Errorf("findKthLargest(%v, %d) = %d, want %d", c.nums, c.k, got, c.want)
		}
	}
}
