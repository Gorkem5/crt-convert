package format

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Gorkem5/crt-convert/internal/table"
)

// CSV layout:
//
//	# name: Something
//	# dice: 1d6
//	roll,1:2,1:1,2:1
//	1,AE,AR,DR
func ReadCSV(r io.Reader) (*table.Table, error) {
	br := bufio.NewReader(skipBOM(r))
	var name, dice string
	var body bytes.Buffer
	for {
		line, err := br.ReadString('\n')
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			k, v, _ := strings.Cut(strings.TrimSpace(trimmed[1:]), ":")
			switch strings.ToLower(strings.TrimSpace(k)) {
			case "name":
				name = strings.TrimSpace(v)
			case "dice":
				dice = strings.TrimSpace(v)
			}
		} else if trimmed != "" {
			body.WriteString(line)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	if dice == "" {
		return nil, fmt.Errorf("csv needs a '# dice: 1d6' line at the top")
	}
	recs, err := csv.NewReader(&body).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(recs) < 2 {
		return nil, fmt.Errorf("csv has no rows")
	}
	head := recs[0]
	if len(head) < 2 || strings.ToLower(strings.TrimSpace(head[0])) != "roll" {
		return nil, fmt.Errorf("first csv column must be 'roll'")
	}
	t, err := build(name, dice, head[1:])
	if err != nil {
		return nil, err
	}
	// csv.Reader enforces the same field count on every record (so rec[0] exists
	// and rows can't be ragged). Don't set FieldsPerRecord = -1 here.
	for i, rec := range recs[1:] {
		roll, err := strconv.Atoi(strings.TrimSpace(rec[0]))
		if err != nil {
			return nil, fmt.Errorf("csv row %d: bad roll %q", i+1, rec[0])
		}
		row := table.Row{Roll: roll}
		for _, f := range rec[1:] {
			c, err := table.ParseCell(f)
			if err != nil {
				return nil, fmt.Errorf("csv row %d: %v", i+1, err)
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

func WriteCSV(w io.Writer, t *table.Table) error {
	if t.Name != "" {
		fmt.Fprintf(w, "# name: %s\n", t.Name)
	}
	fmt.Fprintf(w, "# dice: %s\n", t.Dice)
	cw := csv.NewWriter(w)
	head := []string{"roll"}
	for _, o := range t.Odds {
		head = append(head, o.Label)
	}
	cw.Write(head)
	for _, row := range t.Rows {
		rec := []string{strconv.Itoa(row.Roll)}
		for _, c := range row.Cells {
			rec = append(rec, c.String())
		}
		cw.Write(rec)
	}
	cw.Flush()
	return cw.Error()
}
