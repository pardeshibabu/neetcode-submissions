func longestConsecutive(nums []int) int {

	// Convert list into set/map
	// iterate for all the elements one by one
	// check element - 1 is present or not in the set
	// if present then continue to the next element
	// else start finding the largest consecutive seq for this element 
	//	and update the ans
	
	if len(nums) == 0 { return 0 }

	set := map[int]bool{}
	for _,v := range nums{
		set[v] = true
	}

	ans := 0

	for _, v := range nums{
		largest := 1
		if !set[v-1] {
			for set[v+largest] {
				largest++
			}
			if largest > ans{
				ans = largest
			}
		}
	}
	return ans

}
