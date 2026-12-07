package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// двусвязный список
type Node struct {
	key, value int
	prev, next *Node
}

type LRUCache struct {
	capacity int
	size     int
	head     *Node
	tail     *Node
	cache    map[int]*Node
}

func Constructor(capacity int) LRUCache {
	return LRUCache{
		capacity: capacity,
		cache:    make(map[int]*Node),
	}
}

func (c *LRUCache) removeNode(node *Node) {
	if node.prev != nil {
		node.prev.next = node.next
	} else {
		c.head = node.next
	}
	if node.next != nil {
		node.next.prev = node.prev
	} else {
		c.tail = node.prev
	}
}

func (c *LRUCache) addToHead(node *Node) {
	node.prev = nil
	node.next = c.head
	if c.head != nil {
		c.head.prev = node
	}
	c.head = node
	if c.tail == nil {
		c.tail = node
	}
}

func (c *LRUCache) moveToHead(node *Node) {
	c.removeNode(node)
	c.addToHead(node)
}

func (c *LRUCache) Get(key int) int {
	if node, ok := c.cache[key]; ok {
		c.moveToHead(node)
		return node.value
	}
	return -1
}

func (c *LRUCache) Put(key int, value int) {
	if node, ok := c.cache[key]; ok {
		node.value = value
		c.moveToHead(node)
	} else {
		newNode := &Node{key: key, value: value}
		c.cache[key] = newNode
		c.addToHead(newNode)
		c.size++

		if c.size > c.capacity {
			delete(c.cache, c.tail.key)
			c.removeNode(c.tail)
			c.size--
		}
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	// читаем первую строку (capacity и Q)
	if !scanner.Scan() {
		return
	}
	parts := strings.Fields(scanner.Text())
	if len(parts) < 2 {
		return
	}

	capacity, _ := strconv.Atoi(parts[0])
	q, _ := strconv.Atoi(parts[1])

	cache := Constructor(capacity)
	var result []string

	// читаем Q запросов
	for i := 0; i < q; i++ {
		if !scanner.Scan() {
			break
		}
		line := strings.Fields(scanner.Text())
		if len(line) == 0 {
			continue
		}

		switch line[0] {
		case "SET":
			x, _ := strconv.Atoi(line[1])
			y, _ := strconv.Atoi(line[2])
			cache.Put(x, y)
		case "GET":
			x, _ := strconv.Atoi(line[1])
			res := cache.Get(x)
			result = append(result, strconv.Itoa(res))
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка чтения ввода:", err)
	}

	// Вывод результата
	fmt.Println(strings.Join(result, " "))
}
