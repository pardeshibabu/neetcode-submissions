func maxArea(heights []int) int {
	// initialize ans and then travers each element with two pointer l and r
	// find out min height of lth and rth index element
	// then compute the area with min height multiply with width (r-l)
	// then check max of ans and computed area
	// then increment/ decrement the l or right if
	// lth indexev value is lower then increment the lth index or
	// decrement the rth index
	res, l , r := 0,0,len(heights)-1

	for l < r {
		area := 0
		if heights[l] <= heights[r]{
			area = heights[l] * (r - l)
			l++
		} else {
			area = heights[r] * (r- l)
			r--
		}

		if res < area{
			res = area
		}

	}
	return res

}
