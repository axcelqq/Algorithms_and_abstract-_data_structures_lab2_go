package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

// АТД Множество на основе встроенной хэш-таблицы
type Set struct {
	data map[string]struct{}
}

func NewSet() *Set                { return &Set{data: make(map[string]struct{})} }
func (s *Set) Add(val string)     { s.data[val] = struct{}{} }
func (s *Set) Del(val string)     { delete(s.data, val) }
func (s *Set) At(val string) bool { _, ok := s.data[val]; return ok }

func main() {
	filePath := flag.String("file", "", "Путь до файла с данными")
	query := flag.String("query", "", "Запрос к файлу (SETADD, SETDEL, SET_AT)")
	flag.Parse()

	if *filePath == "" || *query == "" {
		fmt.Println("Использование: go run main2.go --file <путь> --query \"<запрос>\"")
		return
	}

	set := NewSet()

	// 1. чтение данных из файла
	file, err := os.Open(*filePath)
	if err != nil {
		fmt.Printf("Ошибка открытия файла: %v\n", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		set.Add(scanner.Text())
	}

	// проверка на ошибки во время чтения (тот самый warning)
	if err := scanner.Err(); err != nil {
		fmt.Printf("Ошибка чтения файла: %v\n", err)
	}

	// 2. выполнение запроса
	parts := strings.SplitN(*query, " ", 2)
	cmd := parts[0]
	val := ""
	if len(parts) > 1 {
		val = strings.TrimSpace(parts[1])
	}

	switch cmd {
	case "SETADD":
		set.Add(val)
		fmt.Println("OK")
	case "SETDEL":
		set.Del(val)
		fmt.Println("OK")
	case "SET_AT":
		if set.At(val) {
			fmt.Println("1")
		} else {
			fmt.Println("0")
		}
	default:
		fmt.Printf("Неизвестная команда: %s\n", cmd)
	}

	outFile, err := os.Create(*filePath)
	if err == nil {
		defer outFile.Close()
		writer := bufio.NewWriter(outFile)

		for key := range set.data {
			fmt.Fprintln(writer, key)
		}

		writer.Flush()
	} else {
		fmt.Println("Ошибка сохранения в файл:", err)
	}
}
