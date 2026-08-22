func topKFrequent(nums []int, k int) []int {
	m := map[int]int{}

	for _,v := range nums{
		m[v]++
	}

	keys := make([]int, 0, len(m))
	for key, _ := range m{
		keys = append(keys, key)
	} 

	sort.Slice(keys, func(i,j int)bool{
		return m[keys[i]] > m[keys[j]]
	})

	ans := make([]int, k)
	for i:=0; i<k;i++{
		ans[i] = keys[i] 
	}
	return ans
}
