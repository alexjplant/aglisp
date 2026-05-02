package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		lexed, err := lexStatement(line)
		if err != nil {
			fmt.Printf("error lexing: %v\n", err)
		}
		fmt.Printf("lexed %v tokens\n", len(lexed))
		parsed, n, err := parseStatement(lexed)
		if err != nil {
			fmt.Printf("error parsing: %v\n", err)
		}
		fmt.Printf("parsed %v tokens\n", n)
		evaled, err := parsed.evaluate()
		if err != nil {
			fmt.Printf("error evaluating: %v", err)
		}
		fmt.Printf("%v\n", evaled)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}

type operator string

const (
	operatorAdd       operator = "+"
	operatorSubstract operator = "-"
	operatorMultiply  operator = "*"
	operatorDivide    operator = "/"
)

type ast struct {
	s    *literalToken
	ator *operator
	and  []ast
}

func (t ast) evaluate() (int, error) {
	var checkOperandLength = func(n int) error {
		if len(t.and) != n {
			return fmt.Errorf("invalid operand length %v for operator %v", len(t.and), t.ator)
		}
		return nil
	}
	if t.s != nil {
		if t.ator != nil {
			return 0, errors.New("impossible ast state: literal token with operator")
		}
		if t.and != nil && len(t.and) > 0 {
			return 0, errors.New("impossible ast state: literal token and operands")
		}
		x, err := strconv.Atoi(t.s.value)
		if err != nil {
			return 0, errors.New("failed to parse integer from literal token")
		}
		return x, nil
	}
	if t.ator != nil {
		if t.and == nil {
			return 0, errors.New("impossible ast state: nil operands")
		}
		switch *t.ator {
		case operatorAdd:
			err := checkOperandLength(2)
			if err != nil {
				return 0, err
			}
			l, err := t.and[0].evaluate()
			if err != nil {
				return 0, err
			}

			r, err := t.and[1].evaluate()
			if err != nil {
				return 0, err
			}

			return l + r, nil
		}
	}
	if t.and != nil && len(t.and) == 1 {
		return t.and[0].evaluate()
	}
	return 0, errors.New("impossible ast state: all values nil")
}

type token interface{}

type mathToken string

const (
	mathTokenAdd      mathToken = "+"
	mathTokenSubtract mathToken = "-"
	mathTokenMultiply mathToken = "*"
	mathTokenDivide   mathToken = "/"
)

type parenToken string

const (
	parenTokenOpen   parenToken = "("
	parenTokenClosed parenToken = ")"
)

type literalToken struct {
	value string
}

func (s literalToken) String() string {
	return s.value
}

func parseStatement(tokens []token) (*ast, int, error) {
	t := ast{}
	// for i, k := range tokens {
	for i := 0; i < len(tokens); i++ {
		k := tokens[i]
		switch k.(type) {
		case parenToken:
			switch k {
			case parenTokenOpen:
				and, skip, err := parseStatement(tokens[i+1:])
				if err != nil {
					return nil, i, err
				}
				t.and = append(t.and, *and)
				i += skip
			case parenTokenClosed:
				return &t, i + 1, nil
			}
		case mathToken:
			if t.ator != nil {
				return nil, i, errors.New("unexpected operator")
			}
			var ator operator
			switch k {
			case mathTokenAdd:
				ator = operatorAdd
			case mathTokenSubtract:
				ator = operatorSubstract
			case mathTokenMultiply:
				ator = operatorMultiply
			case mathTokenDivide:
				ator = operatorDivide
			}
			t.ator = &ator
		case literalToken:
			if t.ator == nil {
				return nil, i, errors.New("unexpected literal")
			}
			literal, ok := k.(literalToken)
			if !ok {
				return nil, i, errors.New("failed to take address")
			}
			and := ast{s: &literal}
			t.and = append(t.and, and)
		}
	}

	return &t, len(tokens), nil
}

func lexStatement(s string) ([]token, error) {
	var nameToken strings.Builder
	tokens := []token{}

	var writeNameToken = func() {
		if nameToken.Len() > 0 {
			tokens = append(tokens, literalToken{value: nameToken.String()})
		}
		nameToken.Reset()
	}

	for _, c := range s {
		switch {
		case c == '(':
			writeNameToken()
			tokens = append(tokens, parenTokenOpen)
		case c == ')':
			writeNameToken()
			tokens = append(tokens, parenTokenClosed)
		case c == '+':
			writeNameToken()
			tokens = append(tokens, mathTokenAdd)
		case c == '-':
			writeNameToken()
			tokens = append(tokens, mathTokenSubtract)
		case c == '*':
			writeNameToken()
			tokens = append(tokens, mathTokenMultiply)
		case c == '/':
			writeNameToken()
			tokens = append(tokens, mathTokenDivide)
		case c == ' ':
			writeNameToken()
		// case c >= 'a' && c <= 'z':
		// 	fallthrough
		// case c >= 'A' && c <= 'Z':
		// 	fallthrough
		case c >= '0' && c <= '9':
			nameToken.WriteRune(c)
		}
	}
	writeNameToken()
	return tokens, nil
}
