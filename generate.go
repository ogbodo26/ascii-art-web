package main

import "strings"

func GenerateArt(input string, banner map[rune][]string) string {

	words := strings.Split(input, "\n")

	var result []string

	for _, line := range words {

		if line == "" {
			result = append(result, "")
			continue
		}
		render, err := Render(line, banner)
		if err != nil {
			return "error rendering"
		}
		result = append(result, render...)

	}
	return strings.Join(result, "\n")

}
