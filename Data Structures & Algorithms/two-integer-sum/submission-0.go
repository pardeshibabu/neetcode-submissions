func twoSum(nums []int, target int) []int {
    m := map[int]int{}
	for i,v := range nums{
		value, ok := m[target - v]
		if ok {
			return []int{value, i}
		}
		m[v] = i
	}
	return []int{0,1}
}
