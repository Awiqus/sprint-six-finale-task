package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func MorseIdintification(s string) string {
	ruAlphabet := "АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧЫЬЪЭЮабвгдеёжзийклмнопрстуфхцчыьъэюя"
	if len(s) < 1 {
		fmt.Println("Invalid input!")
		return ""
	}
	if strings.ContainsAny(s, ruAlphabet) {
		updS := morse.ToMorse(s)
		return updS
	}

	if strings.Trim(s, ".- ") == "" {
		updS := morse.ToText(s)
		return updS
	}
	return ""
}
