package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"unicode"
)

// структура Стека
type Stack struct {
	data []string
}

func (s *Stack) Push(val string) { s.data = append(s.data, val) }
func (s *Stack) Pop() string {
	if len(s.data) == 0 {
		return ""
	}
	val := s.data[len(s.data)-1]
	s.data = s.data[:len(s.data)-1]
	return val
}
func (s *Stack) Peek() string {
	if len(s.data) == 0 {
		return ""
	}
	return s.data[len(s.data)-1]
}
func (s *Stack) Size() int { return len(s.data) }

// Логика вычисления
func precedence(op string) int {
	if op == "u" {
		return 3
	}
	if op == "*" {
		return 2
	}
	if op == "+" || op == "-" {
		return 1
	}
	return 0
}

func applyTop(vals, ops *Stack) bool {
	if ops.Size() == 0 {
		return false
	}
	op := ops.Pop()

	if op == "u" {
		if vals.Size() < 1 {
			return false
		}
		a, _ := strconv.Atoi(vals.Pop())
		vals.Push(strconv.Itoa(-a))
		return true
	}

	if vals.Size() < 2 {
		return false
	}
	b, _ := strconv.Atoi(vals.Pop())
	a, _ := strconv.Atoi(vals.Pop())

	var res int
	switch op {
	case "+":
		res = a + b
	case "-":
		res = a - b
	case "*":
		res = a * b
	default:
		return false
	}
	vals.Push(strconv.Itoa(res))
	return true
}

func evaluateExpression(s string) (int, bool) {
	vals := &Stack{}
	ops := &Stack{}

	prevNone, prevOperand, prevOperator, prevLparen, prevRparen := 0, 1, 2, 3, 4
	prev := prevNone

	runes := []rune(s)
	for i := 0; i < len(runes); {
		c := runes[i]

		if unicode.IsSpace(c) {
			i++
			continue
		}

		if unicode.IsDigit(c) {
			if prev == prevOperand || prev == prevRparen {
				return 0, false
			}
			j := i
			for j < len(runes) && unicode.IsDigit(runes[j]) {
				j++
			}
			vals.Push(string(runes[i:j]))
			prev = prevOperand
			i = j
		} else if c == '(' {
			if prev == prevOperand || prev == prevRparen {
				return 0, false
			}
			ops.Push("(")
			prev = prevLparen
			i++
		} else if c == ')' {
			if prev != prevOperand && prev != prevRparen {
				return 0, false
			}
			for ops.Size() > 0 && ops.Peek() != "(" {
				if !applyTop(vals, ops) {
					return 0, false
				}
			}
			if ops.Size() == 0 || ops.Peek() != "(" {
				return 0, false
			}
			ops.Pop()
			prev = prevRparen
			i++
		} else if c == '+' || c == '-' || c == '*' {
			unary := (c != '*') && (prev == prevNone || prev == prevOperator || prev == prevLparen)
			if unary {
				if c == '-' {
					ops.Push("u")
				}
				prev = prevOperator
				i++
			} else {
				if prev != prevOperand && prev != prevRparen {
					return 0, false
				}
				op := string(c)
				for ops.Size() > 0 && ops.Peek() != "(" && precedence(ops.Peek()) >= precedence(op) {
					if !applyTop(vals, ops) {
						return 0, false
					}
				}
				ops.Push(op)
				prev = prevOperator
				i++
			}
		} else {
			return 0, false
		}
	}

	if prev != prevOperand && prev != prevRparen {
		return 0, false
	}
	for ops.Size() > 0 {
		if ops.Peek() == "(" {
			return 0, false
		}
		if !applyTop(vals, ops) {
			return 0, false
		}
	}

	if vals.Size() != 1 {
		return 0, false
	}
	res, _ := strconv.Atoi(vals.Peek())
	return res, true
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Введите выражение:")
	if scanner.Scan() {
		input := scanner.Text()
		res, ok := evaluateExpression(input)
		if ok {
			fmt.Println(res)
		} else {
			fmt.Println("Ошибка")
		}
	}
}
