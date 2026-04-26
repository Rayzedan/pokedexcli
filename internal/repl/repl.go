package repl

import "strings"

func CleanInput(text string) []string {
	trimStr := strings.TrimSpace(text)
	lowerStr := strings.ToLower(trimStr)
	var words []string
	var temp string
	for _, s := range lowerStr {
		if s == ' ' {
			if len(temp) == 0 {
				continue
			}
			words = append(words, temp)
			temp = ""
			continue
		}
		temp += string(s)
	}
	if len(temp) > 0 {
		words = append(words, temp)
	}
	return words
}

