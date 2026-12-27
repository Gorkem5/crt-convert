package format

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/Gorkem5/crt-convert/internal/table"
)

type jsonTable struct {
	Name string    `json:"name,omitempty"`
	Dice string    `json:"dice"`
	Odds []string  `json:"odds"`
	Rows []jsonRow `json:"rows"`
}

type jsonRow struct {
	Roll    int      `json:"roll"`
	Results []string `json:"results"`
}

func ReadJSON(r io.Reader) (*table.Table, error) {
	var jt jsonTable
	dec := json.NewDecoder(skipBOM(r))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&jt); err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, fmt.Errorf("json: extra data after the table")
	}
	t, err := build(jt.Name, jt.Dice, jt.Odds)
	if err != nil {
		return nil, err
	}
	for _, jr := range jt.Rows {
		row := table.Row{Roll: jr.Roll}
		for _, s := range jr.Results {
			c, err := table.ParseCell(s)
			if err != nil {
				return nil, fmt.Errorf("roll %d: %v", jr.Roll, err)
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

func WriteJSON(w io.Writer, t *table.Table) error {
	jt := jsonTable{Name: t.Name, Dice: t.Dice.String()}
	for _, o := range t.Odds {
		jt.Odds = append(jt.Odds, o.Label)
	}
	for _, row := range t.Rows {
		jr := jsonRow{Roll: row.Roll}
		for _, c := range row.Cells {
			jr.Results = append(jr.Results, c.String())
		}
		jt.Rows = append(jt.Rows, jr)
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(jt)
}
