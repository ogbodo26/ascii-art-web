package main

import "fmt"

func Render(text string, banner map[rune][]string) ([]string, error) {
	var result []string

	for row := 0; row < 8; row++ {
		var word string
		for _, cha := range text {
			if value, exist := banner[cha]; exist {
				word += value[row]
			} else {
				return nil, fmt.Errorf("invalid character %c", cha)
			}
		}
		result = append(result, word)
	}
	return result, nil
}
