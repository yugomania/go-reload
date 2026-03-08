package main

import (
	"strconv"
	"strings"
	"unicode"
)

func processWords(words []string) []string {
	result := []string{}

	for i := 0; i < len(words); i++ {
		w := words[i]

		if checkForNumber(w) {
			result = transformManyWords(w, words[i+1], result)
			i++ // skip the next word since we already used it

		} else if w == "(hex)" {
			last := result[len(result)-1]
			val, err := strconv.ParseInt(last, 16, 64)
			if err == nil {
				result[len(result)-1] = strconv.FormatInt(val, 10)
			}

		} else if w == "(bin)" {
			last := result[len(result)-1]
			val, err := strconv.ParseInt(last, 2, 64)
			if err == nil {
				result[len(result)-1] = strconv.FormatInt(val, 10)
			}

		} else if w == "(up)" {
			if len(result) > 0 {
				result[len(result)-1] = strings.ToUpper(result[len(result)-1])
			}

		} else if w == "(low)" {
			if len(result) > 0 {
				result[len(result)-1] = strings.ToLower(result[len(result)-1])
			}

		} else if w == "(cap)" {
			if len(result) > 0 {
				result[len(result)-1] = capitalize(result[len(result)-1])
			}

		} else {
			result = append(result, w)
		}
	}

	return result
}

func checkForNumber(w string) bool {
	return strings.HasPrefix(w, "(") && strings.HasSuffix(w, ",")
}

func transformManyWords(w string, nextWord string, result []string) []string {
	// remove ( and , from tag → "up"
	tag := strings.Trim(w, "(,")
	tag = strings.TrimSpace(tag)

	// remove ) from number → "2"
	numStr := strings.Trim(nextWord, ")")
	numStr = strings.TrimSpace(numStr)

	n, err := strconv.Atoi(numStr)
	if err != nil {
		return result
	}

	start := len(result) - n
	if start < 0 {
		start = 0
	}

	for i := start; i < len(result); i++ {
		switch tag {
		case "up":
			result[i] = strings.ToUpper(result[i])
		case "low":
			result[i] = strings.ToLower(result[i])
		case "cap":
			result[i] = capitalize(result[i])
		}
	}

	return result
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

func fixAn(words []string) []string {
	for i := 0; i < len(words)-1; i++ {
		if words[i] == "a" || words[i] == "A" {

			nextWord := words[i+1]
			if len(nextWord) == 0 {
				continue
			}
			firstLetter := rune(nextWord[0])

			if strings.ContainsRune("aeiouAEIOU", firstLetter) || firstLetter == 'h' || firstLetter == 'H' {
				if words[i] == "a" {
					words[i] = "an"
				} else {
					words[i] = "An"
				}
			}
		}
	}
	return words
}
