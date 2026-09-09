func threeSum(nums []int) [][]int {
	res := [][]int{}
	sort.Ints(nums)
	n := len(nums)

	for i := 0; i<n; i++{
		first := nums[i]

		if first > 0{
			break
		}

		if i > 0 && first == nums[i-1]{
			continue
		}

		l, r := i+1, n-1

		for l < r {
			sum := first + nums[l] + nums[r]

			if sum > 0{
				r--
			} else if sum < 0{
				l++
			} else{
				res = append(res, []int{first, nums[l], nums[r]})
				l++
				r--
				for l < r && nums[l] == nums[l-1]{
					l++
				}
			}
		}
	}
	return res

}
