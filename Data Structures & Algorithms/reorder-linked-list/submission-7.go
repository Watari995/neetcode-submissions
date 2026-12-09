/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reorderList(head *ListNode) {
	nodes := make([]*ListNode, 0)
	for cur := head; cur != nil; cur = cur.Next {
		nodes = append(nodes, cur)
	}

	l, r := 0, len(nodes) - 1
	for l < r {
		nodes[l].Next = nodes[r]
		l++
		if l == r {
			break
		}
		nodes[r].Next = nodes[l]
		r--
	}
	nodes[l].Next = nil
}
