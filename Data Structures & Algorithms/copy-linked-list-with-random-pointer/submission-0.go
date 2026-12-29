/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Next *Node
 *     Random *Node
 * }
 */

func copyRandomList(head *Node) *Node {
    mapNode := make(map[*Node]*Node)
	if head == nil {
		return nil
	}
	
	tmp := head
	var prev *Node

	for tmp != nil {
		if _,ok := mapNode[tmp]; !ok {
			mapNode[tmp] = &Node{
				Val: tmp.Val,
				Next: nil,
				Random: nil,
			}
			if prev != nil {
				mapNode[prev].Next = mapNode[tmp]	
			}
			prev = tmp
		}
		tmp = tmp.Next
	}

	tmp = head
	for tmp != nil {
		if _, ok := mapNode[tmp.Random]; ok {
			mapNode[tmp].Random = mapNode[tmp.Random]
		}
		tmp = tmp.Next
	}

	return mapNode[head]
}
