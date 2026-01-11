package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func MorseIdintification(s string) string {
	morseSymbols := ".- "
	if len(s) < 1 {
		fmt.Println("Invalid input!")
		return ""
	}

	if strings.Trim(s, morseSymbols) == "" {
		updS := morse.ToText(s)
		return updS
	} else if strings.Trim(s, morseSymbols) != "" {
		updS := morse.ToMorse(s)
		return updS
	} else {
		return ""
	}
}
