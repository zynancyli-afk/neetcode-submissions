import "slices"
import "cmp"



func mergeKLists(lists []*ListNode) *ListNode {
	nodes := []*ListNode{}
	for _,v := range lists {
		for v != nil {
			nodes=append(nodes,v)
			v=v.Next
		}
	}
	slices.SortFunc(nodes,func(a,b *ListNode)int{
		return cmp.Compare(a.Val, b.Val)
	})
	for i:=0;i < len(nodes);i++{
		if i == len(nodes)-1{
			nodes[i].Next = nil
		}else {
			nodes[i].Next = nodes[i+1]
		}
	}

    if len(nodes)==0 {return nil}
	return nodes[0]
}