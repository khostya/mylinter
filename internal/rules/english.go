package rules

import "unicode"

func CheckEnglishOnly(message string) (bool, string) {
	for _, r := range message {
		if !unicode.IsLetter(r) {
			continue
		}

		if ('a' <= r && r <= 'z') || ('A' <= r && r <= 'Z') {
			continue
		}

		return false, "message must be in English"
	}

	return true, ""
}
