func isAnagram(s string, t string) bool {
	freq1 := map[rune]int{}
	freq2 := map[rune]int{}

	if len(s) != len(t){
		return false
	}

	for _, value := range s {
		fmt.Println(value)
		freq1[value]++
	}
	for _, value := range t {
		freq2[value]++
	}

	for _, value := range s{
		if freq1[value] != freq2[value]{
			return false
		}
	}
	return true
}
