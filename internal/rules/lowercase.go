package rules

import "unicode"

func CheckLowercaseStart(message string) (bool, string) {
	for _, r := range message {
		if !unicode.IsLetter(r) {
			continue
		}
		if unicode.IsLower(r) {
			return true, ""
		}
		return false, "message should start with a lowercase letter"
	}

	return true, ""
}
