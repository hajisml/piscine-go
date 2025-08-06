// Package piscine contains functions for the piscine-go
package piscine

func Capitalize(s string) string {
	if s == "" {
		return ""
	}
	runeS := []rune(s)

	for i, letter := range runeS {
		if i == 0 {
			if letter >= 'a' && letter <= 'z' {
				runeS[i] = (letter - 'a') + 'A'
			}
			continue
		}
		if runeS[i-1] < '0' || runeS[i-1] > '9' && runeS[i-1] < 'A' || runeS[i-1] > 'Z' && runeS[i-1] < 'a' || runeS[i-1] > 'z' {
			if letter >= 'a' && letter <= 'z' {
				runeS[i] = (letter - 'a') + 'A'
			}
            continue
		}
		if letter >= 'A' && letter <= 'Z' {
			runeS[i] = (letter - 'A') + 'a'
		}
	}
	return string(runeS)
}
