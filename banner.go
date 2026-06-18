package main

import (
	"errors"
	"os"
	"strings"
)

func LoadBanner(filename string) (map[rune][]string, error) {
	art := make(map[rune][]string)

	file, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	word := string(file)
	if word == "" {
		return art, errors.New("error file is empty")
	}

	lines := strings.Split(word, "\n")
	if len(lines) != 856 {
		return art, errors.New("error!! lines not complete")
	}

	for cha := ' '; cha <= '~'; cha++ {
		start := (int(cha) - 32) * 9
		art[cha] = lines[start+1 : start+9]
	}
	return art, nil
}
