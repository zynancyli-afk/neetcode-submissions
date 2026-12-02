/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reverseKGroup(head *ListNode, k int) *ListNode {
    dummy := ListNode{}
	next := &dummy
	nodes := []*ListNode{}
	for {
		if len(nodes)==k{
			next.Next = nodes[k-1]
			next = next.Next
			for i := k-1;i > 0;i--{
				next.Next=nodes[i-1]
				next=next.Next
			}
			nodes = []*ListNode{}
			next.Next = head
		}else if head != nil{
			nodes=append(nodes,head)
			head=head.Next
		}else {break}
	}
	return dummy.Next

}
