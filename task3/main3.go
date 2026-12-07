package main

import (
	"bufio"
	"fmt"
	"os"
)

// используем встроенную map как множество
type Set map[string]struct{}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Введите два генома (через пробел или Enter):")

	scanner.Scan()
	// считываем всю строку и разбиваем на два слова
	var g1, g2 string
	fmt.Sscanf(scanner.Text(), "%s %s", &g1, &g2)

	// если считалось некорректно (например, ввод на разных строках)
	if g1 == "" || g2 == "" {
		scanner.Scan()
		fmt.Sscanf(scanner.Text(), "%s", &g2)
	}

	set := make(Set)

	// 1. заносим пары из второго генома
	for i := 0; i < len(g2)-1; i++ {
		pair := g2[i : i+2]
		set[pair] = struct{}{}
	}

	// 2. считаем пары из первого генома
	count := 0
	for i := 0; i < len(g1)-1; i++ {
		pair := g1[i : i+2]
		if _, ok := set[pair]; ok {
			count++
		}
	}

	fmt.Println(count)
}
