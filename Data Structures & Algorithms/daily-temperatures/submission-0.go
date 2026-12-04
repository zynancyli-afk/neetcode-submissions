

func dailyTemperatures(temperatures []int) []int {
	warmer := make([]int, len(temperatures))
	temp := make(map[int]int)
	tlen := len(temperatures)
	max := temperatures[tlen-1]
	for i:=tlen-1;i>=0;i--{
		val := temperatures[i]
		temp[temperatures[i]]=i
		if val < max {
			index := tlen - 1
			for v,k := range temp {
				if v > val && k < index {index = k}
			}
			warmer[i]=index-i
		}
		if max < val {max = val}
	}
	return warmer
}

