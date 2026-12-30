/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	extra := 0
	dummy := &ListNode{-1, nil}
	head := dummy
	for l1 != nil && l2 != nil {
		dummy.Next = &ListNode{(extra+l1.Val+l2.Val)%10, nil}
		extra = (extra+l1.Val+l2.Val)/10
		l1 = l1.Next
		l2 = l2.Next
		dummy = dummy.Next
	}

	if l1 != nil {
		for l1 != nil {
			dummy.Next = &ListNode{(extra+l1.Val)%10, nil}
			extra = (extra+l1.Val)/10
			l1 = l1.Next
			dummy = dummy.Next
		}
	}
	if l2 != nil {
		for l2 != nil {
			dummy.Next = &ListNode{(extra+l2.Val)%10, nil}
			extra = (extra+l2.Val)/10
			l2 = l2.Next
			dummy = dummy.Next
		}
	}
	if extra == 1 {
		dummy.Next = &ListNode{extra, nil}
	}

	return head.Next
}

func reverseList(l *ListNode) *ListNode{
	var prev *ListNode
	for l != nil {
		tmp := l.Next
		l.Next = prev
		prev = l
		l = tmp
	}
	return prev
}


