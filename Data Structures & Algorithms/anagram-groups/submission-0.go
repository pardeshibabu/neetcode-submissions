func groupAnagrams(strs []string) [][]string {

	m := make(map[string][]string)
	for _, v := range strs{
		b := []rune(v)
		sort.Slice(b, func(i,j int)bool{
			return b[i] < b[j]
		})
		m[string(b)] = append(m[string(b)], v)
	}
	ans := [][]string{}
	for _, v := range m{
		ans = append(ans, v)
	}
	return ans

}
