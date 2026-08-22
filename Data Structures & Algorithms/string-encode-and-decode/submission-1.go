type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	final := ""

	for _, v := range strs{
		final += strconv.Itoa(len(v)) + "#" + v
	}
	return final
}

func (s *Solution) Decode(encoded string) []string {
	ans := []string{}

	for i := 0; i<len(encoded); i++{
		j:=i
		for encoded[j] != '#'{
			j++
		}
		l,_ := strconv.Atoi(encoded[i:j])
		start := j + 1
		end := start + l
		str := encoded[start: end]
		ans = append(ans, str)
		i = end - 1
	}

	return ans

}
