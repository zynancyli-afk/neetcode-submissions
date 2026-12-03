func characterReplacement(s string, k int) int {
	maxlen := 0
	
	var isvalid func(a []int)bool
	isvalid = func(a []int)bool{
		max := 0
		sum := 0
		for _,v := range a {
			if v > max {max = v}
			sum+=v
		}
		return sum-max<=k
	}

	start:= 0
	counts := make([]int, 26)
	for e := 0;e < len(s);e++{
		counts[s[e]-'A']++
		for !isvalid(counts){
			counts[s[start]-'A']--
			start++
		}
		if e-start+1 > maxlen {maxlen=e-start+1}
	}
	return maxlen
}

