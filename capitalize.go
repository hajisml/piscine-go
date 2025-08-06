// Package piscine contains functions for the piscine-go
package piscine

func Capitalize(s string) string {
	if s == "" {
		return ""
	}
	runeS := []rune(s)

	for i, letter := range runeS {
		if letter >= 'a' && letter <= 'z' {
			if i == 0 {
				runeS[i] = (letter - 'a') + 'A'
				break
			}
            if letter >= 'A' && letter <= 'Z' {
                runeS[i] = (letter - 'A') + 'a'
				break
            }
			if runeS[i-1] < '0' || runeS[i-1] > '9' && runeS[i-1] < 'A' || runeS[i-1] > 'Z' && runeS[i-1] < 'a' || runeS[i-1] > 'z' {
				runeS[i] = (letter - 'a') + 'A'
			}
		}
	}
	return string(runeS)
}
