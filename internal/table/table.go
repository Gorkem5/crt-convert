package table

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type Dice struct {
	N     int
	Sides int
}

func ParseDice(s string) (Dice, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	i := strings.Index(s, "d")
	if i < 0 {
		return Dice{}, fmt.Errorf("bad dice %q", s)
	}
	n := 1
	if i > 0 {
		var err error
		n, err = strconv.Atoi(s[:i])
		if err != nil || n < 1 {
			return Dice{}, fmt.Errorf("bad dice %q", s)
		}
	}
	sides, err := strconv.Atoi(s[i+1:])
	if err != nil || sides < 2 {
		return Dice{}, fmt.Errorf("bad dice %q", s)
	}
	if n > 10 || sides > 100 {
		return Dice{}, fmt.Errorf("dice %q too big (max 10d100)", s)
	}
	return Dice{N: n, Sides: sides}, nil
}

func (d Dice) String() string { return fmt.Sprintf("%dd%d", d.N, d.Sides) }

func (d Dice) Min() int { return d.N }
func (d Dice) Max() int { return d.N * d.Sides }

// Dist returns the probability of each total, indexed by the total
// (so entries below Min() are zero).
func (d Dice) Dist() []float64 {
	dist := []float64{1}
	for i := 0; i < d.N; i++ {
		next := make([]float64, len(dist)+d.Sides)
		for total, p := range dist {
			if p == 0 {
				continue
			}
			for face := 1; face <= d.Sides; face++ {
				next[total+face] += p / float64(d.Sides)
			}
		}
		dist = next
	}
	return dist
}

// Odds is one column header. Either a ratio (3:1) or a differential (+2).
type Odds struct {
	Label string
	Value float64
	Diff  bool
}

func ParseOdds(s string) (Odds, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Odds{}, fmt.Errorf("empty odds label")
	}
	if i := strings.Index(s, ":"); i >= 0 {
		a, err1 := strconv.Atoi(s[:i])
		d, err2 := strconv.Atoi(s[i+1:])
		if err1 != nil || err2 != nil || a < 1 || d < 1 {
			return Odds{}, fmt.Errorf("bad odds ratio %q", s)
		}
		return Odds{Label: s, Value: float64(a) / float64(d)}, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return Odds{}, fmt.Errorf("bad odds column %q", s)
	}
	return Odds{Label: s, Value: float64(n), Diff: true}, nil
}

type Row struct {
	Roll  int
	Cells []Cell
}

type Table struct {
	Name string
	Dice Dice
	Odds []Odds
	Rows []Row
}

// Equal compares everything that matters for a round trip.
func (t *Table) Equal(o *Table) bool {
	return t.Diff(o) == ""
}

// Diff describes the first difference between two tables, or "" if there is none.
func (t *Table) Diff(o *Table) string {
	if t.Name != o.Name {
		return fmt.Sprintf("name %q vs %q", t.Name, o.Name)
	}
	if t.Dice != o.Dice {
		return fmt.Sprintf("dice %s vs %s", t.Dice, o.Dice)
	}
	if len(t.Odds) != len(o.Odds) {
		return fmt.Sprintf("%d odds columns vs %d", len(t.Odds), len(o.Odds))
	}
	if len(t.Rows) != len(o.Rows) {
		return fmt.Sprintf("%d rows vs %d", len(t.Rows), len(o.Rows))
	}
	for i := range t.Odds {
		if t.Odds[i].Label != o.Odds[i].Label || t.Odds[i].Diff != o.Odds[i].Diff {
			return fmt.Sprintf("column %d is %q vs %q", i+1, t.Odds[i].Label, o.Odds[i].Label)
		}
	}
	for i := range t.Rows {
		a, b := t.Rows[i], o.Rows[i]
		if a.Roll != b.Roll {
			return fmt.Sprintf("row %d is roll %d vs %d", i+1, a.Roll, b.Roll)
		}
		if len(a.Cells) != len(b.Cells) {
			return fmt.Sprintf("roll %d has %d results vs %d", a.Roll, len(a.Cells), len(b.Cells))
		}
		for j := range a.Cells {
			if !a.Cells[j].Equal(b.Cells[j]) {
				return fmt.Sprintf("roll %d @ %s: %s vs %s", a.Roll, t.Odds[j].Label, a.Cells[j], b.Cells[j])
			}
		}
	}
	return ""
}

// Normalize sorts the rows by roll and makes sure the shape is sane
// (same number of cells as odds columns, no duplicate rolls).
func (t *Table) Normalize() error {
	if len(t.Odds) == 0 {
		return fmt.Errorf("table has no odds columns")
	}
	if len(t.Rows) == 0 {
		return fmt.Errorf("table has no rows")
	}
	if strings.ContainsAny(t.Name, "\r\n") {
		return fmt.Errorf("table name can't contain a line break")
	}
	sort.SliceStable(t.Rows, func(i, j int) bool { return t.Rows[i].Roll < t.Rows[j].Roll })
	for i, row := range t.Rows {
		if len(row.Cells) != len(t.Odds) {
			return fmt.Errorf("roll %d has %d results but there are %d odds columns", row.Roll, len(row.Cells), len(t.Odds))
		}
		if i > 0 && t.Rows[i-1].Roll == row.Roll {
			return fmt.Errorf("roll %d appears twice", row.Roll)
		}
	}
	return nil
}

// Cell returns the result for roll r in column col, or nil if there is no such row.
func (t *Table) Cell(r, col int) Cell {
	for _, row := range t.Rows {
		if row.Roll == r && col < len(row.Cells) {
			return row.Cells[col]
		}
	}
	return nil
}
