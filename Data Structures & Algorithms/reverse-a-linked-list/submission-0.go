/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reverseList(head *ListNode) *ListNode {
	var prev *ListNode
	for head != nil {
		
			temp := &ListNode{head.Val, prev}
			prev = temp
		
		head = head.Next
	}
	return prev

}
