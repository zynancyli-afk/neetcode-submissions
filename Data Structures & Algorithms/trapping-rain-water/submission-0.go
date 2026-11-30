func trap(height []int) int {
	l,r := 0, len(height)-1
	lenh := len(height)
	maxleft := make([]int, lenh)
	maxright := make([]int, lenh)
	maxleft[0]=height[l]
	maxright[lenh-1]=height[r]
	for i := 1; i < lenh;i++{maxleft[i]=max(height[i],maxleft[i-1])}
	for i := lenh-2;i >= 0;i--{maxright[i]=max(height[i],maxright[i+1])}
	sum := 0
	for i,v := range height {
		top := min(maxleft[i],maxright[i])
		if v<top{sum+=(top-v)}
	}
	return sum
}
