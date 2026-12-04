// Package calculator evaluates real-valued mathematical expressions.
package calculator

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

type AngleMode uint8

const (
	Radians AngleMode = iota
	Degrees
)

// EvaluateOptions holds evaluation settings. Its zero value uses radians.
type EvaluateOptions struct {
	AngleMode AngleMode
}

type binaryOperation struct {
	precedence int
	right      bool
	apply      func(float64, float64) (float64, error)
}

type function func(float64, EvaluateOptions) (float64, error)

// Evaluate evaluates an expression without retaining or modifying any state.
func Evaluate(expression string, options EvaluateOptions) (float64, error) {
	if options.AngleMode != Radians && options.AngleMode != Degrees {
		return 0, fmt.Errorf("неизвестный режим углов")
	}
	if len(expression) > 8192 {
		return 0, fmt.Errorf("слишком длинное выражение")
	}
	p := parser{input: expression, options: options}
	p.next()
	value, err := p.expression(0)
	if err != nil {
		return 0, err
	}
	if p.token != "" {
		return 0, p.fail("лишний символ " + p.token)
	}
	return finite(value)
}

func finite(value float64) (float64, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("результат вне области действительных конечных чисел")
	}
	return value, nil
}

type parser struct {
	input    string
	offset   int
	position int
	token    string
	depth    int
	options  EvaluateOptions
}

func (p *parser) fail(message string) error {
	return fmt.Errorf("%s (позиция %d)", message, p.position+1)
}

func (p *parser) next() {
	for p.offset < len(p.input) && unicode.IsSpace(rune(p.input[p.offset])) {
		p.offset++
	}
	p.position = p.offset
	if p.offset == len(p.input) {
		p.token = ""
		return
	}
	start := p.offset
	c := p.input[p.offset]
	p.offset++
	if c >= '0' && c <= '9' || c == '.' {
		for p.offset < len(p.input) && (p.input[p.offset] >= '0' && p.input[p.offset] <= '9' || p.input[p.offset] == '.') {
			p.offset++
		}
		if p.offset < len(p.input) && (p.input[p.offset] == 'e' || p.input[p.offset] == 'E') {
			p.offset++
			if p.offset < len(p.input) && (p.input[p.offset] == '+' || p.input[p.offset] == '-') {
				p.offset++
			}
			for p.offset < len(p.input) && p.input[p.offset] >= '0' && p.input[p.offset] <= '9' {
				p.offset++
			}
		}
	} else if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
		for p.offset < len(p.input) && (p.input[p.offset] >= 'a' && p.input[p.offset] <= 'z' || p.input[p.offset] >= 'A' && p.input[p.offset] <= 'Z') {
			p.offset++
		}
	}
	p.token = p.input[start:p.offset]
}

func (p *parser) expression(minimum int) (float64, error) {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > 256 {
		return 0, p.fail("слишком глубокая вложенность")
	}
	left, err := p.prefix()
	if err != nil {
		return 0, err
	}
	for {
		operation, ok := binaryOperations[p.token]
		if !ok || operation.precedence < minimum {
			break
		}
		p.next()
		next := operation.precedence + 1
		if operation.right {
			next--
		}
		right, err := p.expression(next)
		if err != nil {
			return 0, err
		}
		left, err = operation.apply(left, right)
		if err != nil {
			return 0, err
		}
		left, err = finite(left)
		if err != nil {
			return 0, err
		}
	}
	return left, nil
}

func (p *parser) prefix() (float64, error) {
	token := p.token
	switch token {
	case "":
		return 0, p.fail("ожидалось число или функция")
	case "+", "-":
		p.next()
		value, err := p.expression(30)
		if token == "-" {
			value = -value
		}
		return value, err
	case "(":
		p.next()
		value, err := p.expression(0)
		if err != nil {
			return 0, err
		}
		if p.token != ")" {
			return 0, p.fail("ожидалась закрывающая скобка")
		}
		p.next()
		return value, nil
	}
	if token == "pi" {
		p.next()
		return math.Pi, nil
	}
	if fn, ok := functions[strings.ToLower(token)]; ok {
		p.next()
		if p.token != "(" {
			return 0, p.fail("после функции ожидалась скобка")
		}
		p.next()
		value, err := p.expression(0)
		if err != nil {
			return 0, err
		}
		if p.token != ")" {
			return 0, p.fail("ожидалась закрывающая скобка")
		}
		p.next()
		value, err = fn(value, p.options)
		if err != nil {
			return 0, err
		}
		return finite(value)
	}
	value, err := strconv.ParseFloat(token, 64)
	if err != nil {
		return 0, p.fail("неверное число или неизвестная функция: " + token)
	}
	p.next()
	return finite(value)
}
