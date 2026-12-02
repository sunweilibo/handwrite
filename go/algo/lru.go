package algo

type node struct {
	key, val   int
	prev, next *node
}

// LRUCache 哈希表 + 双向链表，Get/Put 均为 O(1)。
type LRUCache struct {
	cap        int
	m          map[int]*node
	head, tail *node // 哨兵：head.next 最新，tail.prev 最旧
}

func Constructor(capacity int) LRUCache {
	head, tail := &node{}, &node{}
	head.next, tail.prev = tail, head
	return LRUCache{
		cap:  capacity,
		m:    make(map[int]*node, capacity),
		head: head,
		tail: tail,
	}
}

func (c *LRUCache) remove(n *node) {
	n.prev.next = n.next
	n.next.prev = n.prev
}

func (c *LRUCache) pushFront(n *node) {
	n.prev, n.next = c.head, c.head.next
	c.head.next.prev = n
	c.head.next = n
}

func (c *LRUCache) Get(key int) int {
	n, ok := c.m[key]
	if !ok {
		return -1
	}
	c.remove(n)
	c.pushFront(n)
	return n.val
}

func (c *LRUCache) Put(key, value int) {
	if n, ok := c.m[key]; ok {
		n.val = value
		c.remove(n)
		c.pushFront(n)
		return
	}

	var n *node
	if len(c.m) == c.cap {
		// 复用被淘汰的节点，省一次分配
		n = c.tail.prev
		c.remove(n)
		delete(c.m, n.key)
		n.key, n.val = key, value
	} else {
		n = &node{key: key, val: value}
	}
	c.pushFront(n)
	c.m[key] = n
}

/**
 * Your LRUCache object will be instantiated and called as such:
 * obj := Constructor(capacity);
 * param_1 := obj.Get(key);
 * obj.Put(key,value);
 */
