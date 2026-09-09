func isPalindrome(s string) bool {
	// traverse each char of the string
	// make two pointers l and r 
	// increament or decreament l and r respectively till next alphanumeric char not found
	// if it's alphanumeric then compare both l and r's char
	// if it is not equal then return false
	// at the end return true
	l, r := 0, len(s)-1

	for l < r {
		for l < r && !isAlphaNumeric(rune(s[l])){
			l++
		}

		for r > l && !isAlphaNumeric(rune(s[r])){
			r--
		}
		if unicode.ToLower(rune(s[l])) != unicode.ToLower(rune(s[r])) {
			return false
		}
		l++
		r--
	}
	return true

}

func isAlphaNumeric(c rune) bool{
	return unicode.IsLetter(c) || unicode.IsDigit(c)
}