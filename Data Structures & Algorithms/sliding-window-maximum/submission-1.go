



func maxSlidingWindow(nums []int, k int) []int {
	m := 0
	var reset func(start int)
	reset = func(start int){
		m = start
		for i:=start+1;i<start+k && i < len(nums);i++{
			if nums[i]>nums[m] {m=i}
		}
	}

	reset(0)
	max := []int{nums[m]}
	for i:=k;i<len(nums);i++{
		if nums[i]>nums[m]{
			m = i
		}else if i-k==m {
			reset(i-k+1)
		}
		max=append(max,nums[m])
	}

	return max
	
}
