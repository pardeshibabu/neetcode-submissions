func isValid(s string) bool {
    
	if len(s) <= 1 {	return false }
	stack := []rune{}

	for i := 0; i < len(s); i++{
		if s[i] == '(' || s[i] == '{' || s[i] == '['{
			stack = append(stack, rune(s[i]))
		} else {
			if len(stack) == 0 || stack[len(stack)-1] != FindOpen(rune(s[i])){
				return false
			} 
			stack = stack[:len(stack)-1]
		}
	}

	return len(stack) == 0
}

func FindOpen(s rune) rune{
	switch s {
		case ')':
			return '('
		case '}':
			return '{'
		case ']':
			return '['
		default :
			return ' '
	}
}
