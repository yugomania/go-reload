package main

func fixPunctuation(words []string) []string {
	result := []string{}

	for i := 0; i < len(words); i++ {
		w := words[i]

		if isOnlyPunctuation(w) {
			if len(result) > 0 {
				result[len(result)-1] += w
			}

		} else if startsWithPunctuation(w) {
			if len(result) > 0 {
				punct, word := splitLeadingPunctuation(w)
				result[len(result)-1] += punct
				result = append(result, word)
			}

		} else {
			result = append(result, w)
		}
	}

	return result
}

func isOnlyPunctuation(w string) bool {
	for _, r := range w {
		if r != '.' && r != ',' && r != '!' && r != '?' && r != ':' && r != ';' {
			return false
		}
	}
	return len(w) > 0
}

func startsWithPunctuation(w string) bool {
	if len(w) == 0 {
		return false
	}
	r := rune(w[0])
	return r == '.' || r == ',' || r == '!' || r == '?' || r == ':' || r == ';'
}

func splitLeadingPunctuation(w string) (string, string) {
	i := 0
	for i < len(w) {
		r := rune(w[i])
		if r != '.' && r != ',' && r != '!' && r != '?' && r != ':' && r != ';' {
			break
		}
		i++
	}
	return w[:i], w[i:]
}

func fixQuotes(text string) string {
	runes := []rune(text)
	result := []rune{}
	i := 0
	quoteOpen := false

	for i < len(runes) {
		if runes[i] == '\'' {
			if !quoteOpen {
				// opening quote — remove spaces after it
				result = append(result, '\'')
				i++
				for i < len(runes) && runes[i] == ' ' {
					i++
				}
				quoteOpen = true
			} else {
				// closing quote — remove spaces before it
				for len(result) > 0 && result[len(result)-1] == ' ' {
					result = result[:len(result)-1]
				}
				result = append(result, '\'')
				i++
				quoteOpen = false
			}
		} else {
			result = append(result, runes[i])
			i++
		}
	}

	return string(result)
}
