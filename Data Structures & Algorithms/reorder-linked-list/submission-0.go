/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reorderList(head *ListNode) {
	reversed, length := reverseList(head)
	if length == 0 || length == 1 {
		return
	}
	fmt.Println(length)
	ans := &ListNode{}
	tempHead := ans
	for length > 0 {
		if length == 1 {
			ans.Next = head
			ans = ans.Next
			length-- 
		}else {
			ans.Next = head
			head = head.Next
			ans = ans.Next
			ans.Next = reversed
			reversed = reversed.Next
			ans = ans.Next
			length -= 2
		}
	}
	ans.Next = nil
	head = tempHead.Next

	return
}

func reverseList(head *ListNode) (*ListNode, int) {
	if head == nil {
		return head, 0
	}
	reverse := &ListNode{head.Val, nil}
	length := 1
	head = head.Next
	for head != nil {
		temp := &ListNode{head.Val, reverse}
		reverse = temp
		head = head.Next
		length++
	}
	return reverse, length
}