/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
    newList :=  &ListNode{}
	head := newList
	for list1 != nil && list2 != nil {
		if list1.Val < list2.Val{
			newList.Next = list1
			list1 = list1.Next
		}else {
			newList.Next = list2
			list2 = list2.Next
		}
		if newList.Next != nil{
			newList = newList.Next
		}
	}

	if list1 != nil {
		newList.Next = list1
	}
	if list2 != nil {
		newList.Next = list2
	}
	return head.Next
}
