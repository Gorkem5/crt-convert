package format

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Gorkem5/crt-convert/internal/table"
)

// ReadText parses the native .crt format:
//
//	# comment
//	name: Standard Combat
//	dice: 1d6
//	odds: 1:2 1:1 2:1
//	1   | AE | AR | DR
//	2-3 | AR | DR | DR
func ReadText(r io.Reader) (*table.Table, error) {
	t := &table.Table{}
	haveDice := false
	sc := bufio.NewScanner(skipBOM(r))
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if isRowLine(line) {
			if len(t.Odds) == 0 {
				return nil, fmt.Errorf("line %d: row before the odds: header", lineNo)
			}
			parts := strings.Split(line, "|")
			lo, hi, err := parseRollRange(strings.TrimSpace(parts[0]))
			if err != nil {
				return nil, fmt.Errorf("line %d: %v", lineNo, err)
			}
			cells := make([]table.Cell, 0, len(parts)-1)
			for _, p := range parts[1:] {
				c, err := table.ParseCell(p)
				if err != nil {
					return nil, fmt.Errorf("line %d: %v", lineNo, err)
				}
				cells = append(cells, c)
			}
			for roll := lo; roll <= hi; roll++ {
				// each row gets its own copy of the slice
				t.Rows = append(t.Rows, table.Row{Roll: roll, Cells: append([]table.Cell(nil), cells...)})
			}
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("line %d: don't understand %q", lineNo, line)
		}
		val = strings.TrimSpace(val)
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "name":
			t.Name = val
		case "dice":
			d, err := table.ParseDice(val)
			if err != nil {
				return nil, fmt.Errorf("line %d: %v", lineNo, err)
			}
			t.Dice = d
			haveDice = true
		case "odds":
			for _, f := range strings.Fields(val) {
				o, err := table.ParseOdds(f)
				if err != nil {
					return nil, fmt.Errorf("line %d: %v", lineNo, err)
				}
				t.Odds = append(t.Odds, o)
			}
		default:
			return nil, fmt.Errorf("line %d: unknown header %q", lineNo, key)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if !haveDice {
		return nil, fmt.Errorf("missing dice: header")
	}
	if err := t.Normalize(); err != nil {
		return nil, err
	}
	return t, nil
}

// a row starts with a digit and has a pipe; headers never start with a digit
func isRowLine(line string) bool {
	return line[0] >= '0' && line[0] <= '9' && strings.Contains(line, "|")
}

func sameCells(a, b table.Row) bool {
	for i := range a.Cells {
		if !a.Cells[i].Equal(b.Cells[i]) {
			return false
		}
	}
	return true
}

func parseRollRange(s string) (int, int, error) {
	if a, b, ok := strings.Cut(s, "-"); ok {
		lo, err1 := strconv.Atoi(strings.TrimSpace(a))
		hi, err2 := strconv.Atoi(strings.TrimSpace(b))
		if err1 != nil || err2 != nil || hi < lo {
			return 0, 0, fmt.Errorf("bad roll range %q", s)
		}
		return lo, hi, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, 0, fmt.Errorf("bad roll %q", s)
	}
	return n, n, nil
}

func WriteText(w io.Writer, t *table.Table) error {
	return writeText(w, t, false)
}

// WriteTextCollapsed is like WriteText but merges neighbouring rolls with
// identical results into ranges (4-5 | ...).
func WriteTextCollapsed(w io.Writer, t *table.Table) error {
	return writeText(w, t, true)
}

func writeText(w io.Writer, t *table.Table, collapse bool) error {
	bw := bufio.NewWriter(w)
	if t.Name != "" {
		fmt.Fprintf(bw, "name: %s\n", t.Name)
	}
	fmt.Fprintf(bw, "dice: %s\n", t.Dice)
	labels := make([]string, len(t.Odds))
	for i, o := range t.Odds {
		labels[i] = o.Label
	}
	fmt.Fprintf(bw, "odds: %s\n", strings.Join(labels, " "))
	for i := 0; i < len(t.Rows); i++ {
		row := t.Rows[i]
		label := strconv.Itoa(row.Roll)
		if collapse {
			j := i
			for j+1 < len(t.Rows) && t.Rows[j+1].Roll == t.Rows[j].Roll+1 && sameCells(row, t.Rows[j+1]) {
				j++
			}
			if j > i {
				label = fmt.Sprintf("%d-%d", row.Roll, t.Rows[j].Roll)
				i = j
			}
		}
		fmt.Fprintf(bw, "%-5s", label)
		for k, c := range row.Cells {
			if k == len(row.Cells)-1 {
				fmt.Fprintf(bw, " | %s", c.String())
			} else {
				fmt.Fprintf(bw, " | %-5s", c.String())
			}
		}
		bw.WriteString("\n")
	}
	return bw.Flush()
}
