package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func AutomaticDetection(par string) (string, error) {

	if strings.TrimSpace(par) == "" {
		return "", errors.New("empty lines")
	}
	
	detect := strings.ContainsAny(par, ".- ") // если true из морзе в текст, false из текста в морзе
	if detect {
		text := morse.ToText(par)
		if text == "" {
			return "", errors.New("conversion error in text")
		}
		return text, nil
	} else {
		morseCode := morse.ToMorse(par)
		if morseCode == "" {
			return "", errors.New("conversion error in morse")
		}
		return morseCode, nil
	}
}
