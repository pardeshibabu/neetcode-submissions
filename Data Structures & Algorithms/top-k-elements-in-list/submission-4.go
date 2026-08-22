
type MinHeap [][2]int

func (h MinHeap) Len() int            { return len(h) }
func (h MinHeap) Less(i, j int) bool  { return h[i][1] < h[j][1] }
func (h MinHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *MinHeap) Push(x interface{}) { *h = append(*h, x.([2]int)) }
func (h *MinHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}



func topKFrequent(nums []int, k int) []int {
	
	freq := map[int]int{}
	for _, v := range nums{
		freq[v]++
	}

	minHeap := &MinHeap{}
	heap.Init(minHeap)
	
	for num, f := range freq{
		heap.Push(minHeap, [2]int{num, f})
		if minHeap.Len() > k{
			heap.Pop(minHeap)
		}
	}
	res := make([]int, k)
	for i := k-1; i >= 0 ;i--{
		res[i] = heap.Pop(minHeap).([2]int)[0]
	}
	return res
	// m := map[int]int{}
	// for _,v := range nums{
	// 	m[v]++
	// }

	// keys := make([]int, 0, len(m))
	// for key, _ := range m{
	// 	keys = append(keys, key)
	// } 

	// sort.Slice(keys, func(i,j int)bool{
	// 	return m[keys[i]] > m[keys[j]]
	// })

	// ans := make([]int, k)
	// for i:=0; i<k;i++{
	// 	ans[i] = keys[i] 
	// }
	// return ans
}
