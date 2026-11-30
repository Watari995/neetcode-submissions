/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func removeNthFromEnd(head *ListNode, n int) *ListNode {
	dummy := &ListNode{Val: 0, Next: head}		
	// ahead of slow by n step
	fast := dummy
	slow := dummy
	for range n {
		fast = fast.Next
	}

	for fast.Next != nil {
		fast = fast.Next
		slow = slow.Next 
	}

	slow.Next = slow.Next.Next
	return dummy.Next
}
