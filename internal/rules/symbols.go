package rules

func CheckAllowedMessageSymbol(message string, allowed map[rune]struct{}) (bool, string) {
	for _, char := range message {
		if !isAllowedMessageSymbol(char, allowed) {
			return false, "message contains special symbols or emoji"
		}
	}

	return true, ""
}

func isAllowedMessageSymbol(r rune, allowed map[rune]struct{}) bool {
	if _, ok := allowed[r]; ok {
		return true
	}

	if r == ' ' {
		return true
	}
	if r >= 'a' && r <= 'z' {
		return true
	}
	if r >= 'A' && r <= 'Z' {
		return true
	}
	if r >= '0' && r <= '9' {
		return true
	}

	return false
}
