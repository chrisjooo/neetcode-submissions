/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reorderList(head *ListNode) {
	if head == nil || head.Next == nil {
		return
	}
	
	slow, fast := head, head.Next

	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}

	firstGroup := head
	secondGroup := slow.Next
	slow.Next = nil
	// reverse second
	var prev *ListNode
	for secondGroup != nil {
		tmp := secondGroup.Next
		secondGroup.Next = prev
		prev = secondGroup
		secondGroup = tmp
	}

	secondGroup = prev

	// merge
	merge := &ListNode{}
	tmpMerge := merge
	for secondGroup != nil {
		merge.Next = firstGroup
		firstGroup = firstGroup.Next
		merge = merge.Next
		merge.Next = secondGroup
		secondGroup = secondGroup.Next
		merge = merge.Next
	}

	if firstGroup != nil {
		merge.Next = firstGroup
	}

	head = tmpMerge.Next
}