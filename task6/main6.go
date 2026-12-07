package main

import (
	"fmt"
	"time"
)

const (
	EMPTY    = 0
	OCCUPIED = 1
	DELETED  = 2
)

type Entry struct {
	key   string
	state int
}

type HashTable struct {
	table      []Entry
	capacity   int
	size       int
	method     int // 1 - линейное пробирование, 2 - двойное хеширование
	collisions int
}

// первая хэш-функция (djb2)
func hash1(key string, mod int) int {
	h := 5381
	for _, c := range key {
		h = (h << 5) + h + int(c)
	}
	if h < 0 {
		h = -h
	}
	return h % mod
}

// вторая хэш-функция (sdbm) для двойного хеширования
func hash2(key string, mod int) int {
	h := 0
	for _, c := range key {
		h = int(c) + (h << 6) + (h << 16) - h
	}
	if h < 0 {
		h = -h
	}
	step := h % mod
	if step == 0 {
		step = 1
	}
	return step
}

// поиск следующего простого числа для размера таблицы
func nextPrime(n int) int {
	for {
		isPrime := true
		if n <= 1 {
			n++
			continue
		}
		if n == 2 {
			return n
		}
		if n%2 == 0 {
			n++
			continue
		}
		for i := 3; i*i <= n; i += 2 {
			if n%i == 0 {
				isPrime = false
				break
			}
		}
		if isPrime {
			return n
		}
		n++
	}
}

func NewHashTable(cap int, method int) *HashTable {
	c := nextPrime(cap)
	ht := &HashTable{
		table:    make([]Entry, c),
		capacity: c,
		method:   method,
	}
	for i := 0; i < c; i++ {
		ht.table[i].state = EMPTY
	}
	return ht
}

func (ht *HashTable) Insert(key string) {
	idx := hash1(key, ht.capacity)
	step := hash2(key, ht.capacity)

	for i := 0; ; i++ {
		pos := (idx + i) % ht.capacity
		if ht.method == 2 {
			pos = (idx + i*step) % ht.capacity
		}

		if ht.table[pos].state == EMPTY || ht.table[pos].state == DELETED {
			ht.table[pos].key = key
			ht.table[pos].state = OCCUPIED
			ht.size++
			return
		}
		if ht.table[pos].state == OCCUPIED {
			if ht.table[pos].key == key {
				return
			}
			ht.collisions++
		}
	}
}

func (ht *HashTable) Search(key string) bool {
	idx := hash1(key, ht.capacity)
	step := hash2(key, ht.capacity)

	for i := 0; i <= ht.capacity; i++ {
		pos := (idx + i) % ht.capacity
		if ht.method == 2 {
			pos = (idx + i*step) % ht.capacity
		}

		if ht.table[pos].state == EMPTY {
			return false
		}
		if ht.table[pos].state == OCCUPIED && ht.table[pos].key == key {
			return true
		}
	}
	return false
}

func runEmpiricalTest(capacity, n int) {
	fmt.Println("1. Линейное пробирование:")
	ht1 := NewHashTable(capacity, 1)

	start := time.Now()
	for i := 0; i < n; i++ {
		ht1.Insert(fmt.Sprintf("Key_%d", i))
	}
	insertTime := time.Since(start).Microseconds()

	start = time.Now()
	for i := 0; i < n; i++ {
		ht1.Search(fmt.Sprintf("Key_%d", i))
	}
	searchTime := time.Since(start).Microseconds()

	fmt.Printf("   - Вставка:   %d мкс\n", insertTime)
	fmt.Printf("   - Поиск:    %d мкс\n", searchTime)
	fmt.Printf("   - Коллизии: %d\n\n", ht1.collisions)

	fmt.Println("2. Двойное хеширование:")
	ht2 := NewHashTable(capacity, 2)

	start = time.Now()
	for i := 0; i < n; i++ {
		ht2.Insert(fmt.Sprintf("Key_%d", i))
	}
	insertTime = time.Since(start).Microseconds()

	start = time.Now()
	for i := 0; i < n; i++ {
		ht2.Search(fmt.Sprintf("Key_%d", i))
	}
	searchTime = time.Since(start).Microseconds()

	fmt.Printf("   - Вставка:   %d мкс\n", insertTime)
	fmt.Printf("   - Поиск:    %d мкс\n", searchTime)
	fmt.Printf("   - Коллизии: %d\n\n", ht2.collisions)
}

func longestSubstring() {
	fmt.Println("Подзадание 6.2: Самая длинная подстрока")
	var s string
	fmt.Print("Введите строку: ")
	fmt.Scanln(&s)

	lastSeen := make(map[byte]int)
	maxLen := 0
	left := 0
	startIdx := 0

	for right := 0; right < len(s); right++ {
		if idx, found := lastSeen[s[right]]; found && idx >= left {
			left = idx + 1
		}
		lastSeen[s[right]] = right
		if right-left+1 > maxLen {
			maxLen = right - left + 1
			startIdx = left
		}
	}

	if maxLen > 0 {
		fmt.Printf("Вывод: %d (%s)\n", maxLen, s[startIdx:startIdx+maxLen])
	} else {
		fmt.Printf("Вывод: 0 ()\n")
	}
}

func main() {
	fmt.Println("Подзадание 6.1: Эмпирический тест хеш-таблиц")
	var cap, n int
	fmt.Print("Введите размер хеш-таблицы: ")
	fmt.Scanln(&cap)
	fmt.Print("Введите количество элементов N ): ")
	fmt.Scanln(&n)
	fmt.Println()

	runEmpiricalTest(cap, n)
	longestSubstring()
}
