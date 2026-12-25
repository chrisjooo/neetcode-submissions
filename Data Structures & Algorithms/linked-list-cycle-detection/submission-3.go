/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func hasCycle(head *ListNode) bool {
	if head == nil || head.Next == nil || head.Next.Next == nil {
		return false
	}
    tortoise, hare := head.Next, head.Next.Next

	for tortoise != hare && tortoise != nil && hare != nil {
		tortoise = tortoise.Next
		if hare.Next != nil {
			hare = hare.Next.Next
		}else {
			return false
		}
		
	}

	if tortoise == nil || hare == nil {
		return false
	}
	return true
}
