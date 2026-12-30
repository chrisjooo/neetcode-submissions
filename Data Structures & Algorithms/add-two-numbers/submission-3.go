/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
    reverseL1, reverseL2 := l1, l2
	extra := 0
	dummy := &ListNode{-1, nil}
	head := dummy
	for reverseL1 != nil && reverseL2 != nil {
		dummy.Next = &ListNode{(extra+reverseL1.Val+reverseL2.Val)%10, nil}
		extra = (extra+reverseL1.Val+reverseL2.Val)/10
		reverseL1 = reverseL1.Next
		reverseL2 = reverseL2.Next
		dummy = dummy.Next
	}

	if reverseL1 != nil {
		for reverseL1 != nil {
			dummy.Next = &ListNode{(extra+reverseL1.Val)%10, nil}
			extra = (extra+reverseL1.Val)/10
			reverseL1 = reverseL1.Next
			dummy = dummy.Next
		}
	}
	if reverseL2 != nil {
		for reverseL2 != nil {
			dummy.Next = &ListNode{(extra+reverseL2.Val)%10, nil}
			extra = (extra+reverseL2.Val)/10
			reverseL2 = reverseL2.Next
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


