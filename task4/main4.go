package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"
)

func countUppercase(s string) int {
	count := 0
	for _, r := range s {
		if unicode.IsUpper(r) {
			count++
		}
	}
	return count
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	var n int
	if !scanner.Scan() {
		return
	}
	fmt.Sscan(scanner.Text(), &n)

	// словарь: ключ = слово в нижнем регистре, значение = множество точных написаний
	dict := make(map[string]map[string]struct{})

	// чтение N слов в словарь
	for i := 0; i < n; i++ {
		if scanner.Scan() {
			word := scanner.Text()
			lower := strings.ToLower(word)
			if dict[lower] == nil {
				dict[lower] = make(map[string]struct{})
			}
			dict[lower][word] = struct{}{}
		}
	}

	// чтение текста для проверки (до конца файла)
	errorsCount := 0
	for scanner.Scan() {
		text := scanner.Text()
		words := strings.Fields(text)
		for _, word := range words {
			lower := strings.ToLower(word)

			// если слово есть в словаре
			if variants, ok := dict[lower]; ok {
				// проверяем, совпало ли с точным написанием
				if _, exactMatch := variants[word]; !exactMatch {
					errorsCount++
				}
			} else {
				// если слова нет в словаре, оно правильное, только если ударение ровно одно
				if countUppercase(word) != 1 {
					errorsCount++
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка чтения ввода:", err)
	}

	fmt.Println(errorsCount)
}
