package table

import (
	"fmt"
	"strconv"
	"strings"
)

// Token is a single combat result like AE or A1. A cell is one or more
// tokens joined with "/", e.g. "A1/DR".
type Token struct {
	Code string // NE AE DE AR DR A D EX
	N    int    // step loss for A, D, EX. 0 for the others
}

type Cell []Token

func (t Token) String() string {
	switch t.Code {
	case "A", "D":
		return t.Code + strconv.Itoa(t.N)
	case "EX":
		if t.N > 1 {
			return "EX" + strconv.Itoa(t.N)
		}
		return "EX"
	}
	return t.Code
}

func (c Cell) String() string {
	if len(c) == 0 {
		return "NE"
	}
	parts := make([]string, len(c))
	for i, t := range c {
		parts[i] = t.String()
	}
	return strings.Join(parts, "/")
}

func (c Cell) Equal(o Cell) bool {
	return c.String() == o.String()
}

func parseToken(s string) (Token, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	switch s {
	case "", "-", "NE":
		return Token{Code: "NE"}, nil
	case "AE", "DE", "AR", "DR":
		return Token{Code: s}, nil
	case "EX":
		return Token{Code: "EX", N: 1}, nil
	}
	if strings.HasPrefix(s, "EX") {
		n, err := strconv.Atoi(s[2:])
		if err != nil || n < 1 {
			return Token{}, fmt.Errorf("bad exchange result %q", s)
		}
		return Token{Code: "EX", N: n}, nil
	}
	if s[0] == 'A' || s[0] == 'D' {
		n, err := strconv.Atoi(s[1:])
		if err != nil || n < 1 {
			return Token{}, fmt.Errorf("unknown result %q", s)
		}
		return Token{Code: s[:1], N: n}, nil
	}
	return Token{}, fmt.Errorf("unknown result %q", s)
}

// ParseCell parses something like "DR", "A1/DR" or "-".
func ParseCell(s string) (Cell, error) {
	var cell Cell
	parts := strings.Split(s, "/")
	for _, p := range parts {
		if len(parts) > 1 && strings.TrimSpace(p) == "" {
			return nil, fmt.Errorf("empty result in %q", s)
		}
		tok, err := parseToken(p)
		if err != nil {
			return nil, err
		}
		cell = append(cell, tok)
	}
	if len(cell) > 1 {
		for _, t := range cell {
			if t.Code == "NE" {
				return nil, fmt.Errorf("NE can't be combined with other results: %q", s)
			}
		}
	}
	if len(cell) == 1 && cell[0].Code == "NE" {
		return Cell{{Code: "NE"}}, nil
	}
	return cell, nil
}
