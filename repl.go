package main

import (
	"strings"
)

func cleanInput(text string) []string {
	res := []string{}
	if text == "" {
		return res
	}
	splitText := strings.Split(text, " ")

	for _, word := range splitText {
		word = strings.ToLower(strings.TrimSpace(word))
		if word == "" {
			continue
		}
		res = append(res, word)
	}

	return res
}
