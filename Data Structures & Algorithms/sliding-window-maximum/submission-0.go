



func maxSlidingWindow(nums []int, k int) []int {
	m := nums[0]
	var reset func(start int)
	reset = func(start int){
		m = nums[start]
		for i:=start+1;i<start+k && i < len(nums);i++{
			if nums[i]>m {m=nums[i]}
		}
	}

	reset(0)
	max := []int{m}
	for i:=k;i<len(nums);i++{
		if nums[i]>m{
			m = nums[i]
		}else if nums[i-k]==m {
			reset(i-k+1)
		}
		max=append(max,m)
	}

	return max
	
}
