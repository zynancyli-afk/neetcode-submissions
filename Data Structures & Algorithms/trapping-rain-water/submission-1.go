func trap(height []int) int {
	l,r := 0, len(height)-1
	maxleft:=height[l]
	maxright:=height[r]
	sum := 0
	for l < r {
		if maxleft < maxright {
			l++
			if height[l]<maxleft {
				sum+=(maxleft-height[l])
			}else {
				maxleft=height[l]
			}	
		}else {
			r--
			if height[r]<maxright{
				sum+=(maxright-height[r])
			}else {
				maxright = height[r]
			}
		}
	}
	return sum
}
