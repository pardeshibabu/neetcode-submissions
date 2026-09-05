func productExceptSelf(nums []int) []int {
	prefix := make([]int, len(nums))
	sufix := make([]int, len(nums))

	prefix[0] = 1
	for i:=1; i<len(nums); i++{
		prefix[i] = prefix[i-1]*nums[i-1]
	}

	sufix[len(nums)-1] = 1
	for i := len(nums)-2; i>=0; i--{
		sufix[i] = sufix[i+1] * nums[i+1]
	}

	res := make([]int, len(nums))

	for i:=0; i<len(nums); i++{
		res[i] = prefix[i]*sufix[i]
	}

	return res
}
