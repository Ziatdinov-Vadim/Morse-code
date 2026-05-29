package service

import (
	"errors"
	"strings"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func ConvertAvto (input string)(string, error) {

	input = strings.TrimSpace(input)
	if input =="" {
		return"", errors.New("Передана пустая строка")
		
	}
	Morse := strings.IndexFunc(input, func(r rune) bool {return r != '.' && r != '-' && r != ' '}) !=-1
		

	if  Morse {
		result := morse.ToMorse(input)
		if result =="" {
			return"", errors.New("ошибка конвертации текста")
		} 
		return result, nil 

	}
	 result := morse.ToText(input)
	 if result=="" {
		return "", errors.New("ошибка конвертации азбуки морзе")
	 }
	 return result, nil

}
