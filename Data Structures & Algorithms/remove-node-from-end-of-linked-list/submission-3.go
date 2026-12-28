/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func removeNthFromEnd(head *ListNode, n int) *ListNode {
    idx := 1
	var prev *ListNode
	dummy := &ListNode{-1,head}
	temp := head
	for idx != n {
		temp = temp.Next
		idx++
	}

	for temp != nil {
		prev= dummy
		temp=temp.Next
		dummy=dummy.Next
	}

	if prev.Val == -1 {
		return dummy.Next
	}

	prev.Next = prev.Next.Next

	return head
}
