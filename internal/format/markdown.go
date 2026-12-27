package format

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Gorkem5/crt-convert/internal/table"
)

// Markdown layout:
//
//	## Table name
//
//	Dice: 1d6
//
//	| Roll | 1:2 | 1:1 |
//	|------|-----|-----|
//	| 1    | AE  | AR  |
func ReadMarkdown(r io.Reader) (*table.Table, error) {
	var name, dice string
	var rows [][]string
	sc := bufio.NewScanner(skipBOM(r))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case line == "":
			continue
		case strings.HasPrefix(line, "#"):
			if name == "" {
				name = strings.TrimSpace(strings.TrimLeft(line, "#"))
			}
		case strings.HasPrefix(strings.ToLower(line), "dice:"):
			dice = strings.TrimSpace(line[5:])
		case strings.HasPrefix(line, "|"):
			cells := splitMdRow(line)
			if isSeparator(cells) {
				continue
			}
			rows = append(rows, cells)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if dice == "" {
		return nil, fmt.Errorf("markdown needs a 'Dice: 1d6' line")
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("markdown table has no rows")
	}
	head := rows[0]
	if len(head) < 2 || !strings.EqualFold(head[0], "roll") {
		return nil, fmt.Errorf("first column of the markdown table must be 'Roll'")
	}
	t, err := build(name, dice, head[1:])
	if err != nil {
		return nil, err
	}
	for _, rec := range rows[1:] {
		roll, err := strconv.Atoi(rec[0])
		if err != nil {
			return nil, fmt.Errorf("bad roll %q", rec[0])
		}
		row := table.Row{Roll: roll}
		for _, f := range rec[1:] {
			c, err := table.ParseCell(f)
			if err != nil {
				return nil, fmt.Errorf("roll %d: %v", roll, err)
			}
			row.Cells = append(row.Cells, c)
		}
		t.Rows = append(t.Rows, row)
	}
	if err := t.Normalize(); err != nil {
		return nil, err
	}
	return t, nil
}

// FIXME: escaped pipes (\|) inside a cell aren't handled, results never
// contain one so it only matters for the heading/odds labels.
func splitMdRow(line string) []string {
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	parts := strings.Split(line, "|")
	for i, p := range parts {
		parts[i] = strings.Trim(strings.TrimSpace(p), "*`")
	}
	return parts
}

func isSeparator(cells []string) bool {
	for _, c := range cells {
		if strings.Trim(c, "-: ") != "" {
			return false
		}
	}
	return true
}

func WriteMarkdown(w io.Writer, t *table.Table) error {
	bw := bufio.NewWriter(w)
	if t.Name != "" {
		fmt.Fprintf(bw, "## %s\n\n", t.Name)
	}
	fmt.Fprintf(bw, "Dice: %s\n\n", t.Dice)
	bw.WriteString("| Roll |")
	for _, o := range t.Odds {
		fmt.Fprintf(bw, " %s |", o.Label)
	}
	bw.WriteString("\n|---|")
	for range t.Odds {
		bw.WriteString("---|")
	}
	bw.WriteString("\n")
	for _, row := range t.Rows {
		fmt.Fprintf(bw, "| %d |", row.Roll)
		for _, c := range row.Cells {
			fmt.Fprintf(bw, " %s |", c)
		}
		bw.WriteString("\n")
	}
	return bw.Flush()
}
