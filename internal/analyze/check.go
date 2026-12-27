package analyze

import (
	"fmt"

	"github.com/Gorkem5/crt-convert/internal/table"
)

type Severity int

const (
	Warning Severity = iota
	Error
)

func (s Severity) String() string {
	if s == Error {
		return "error"
	}
	return "warning"
}

type Issue struct {
	Sev Severity
	Msg string
}

// Check looks for things that are probably mistakes in the table. It never
// modifies it.
func Check(t *table.Table) []Issue {
	var out []Issue
	add := func(sev Severity, format string, args ...any) {
		out = append(out, Issue{sev, fmt.Sprintf(format, args...)})
	}

	// rolls vs dice
	have := map[int]bool{}
	for _, row := range t.Rows {
		have[row.Roll] = true
		if row.Roll < t.Dice.Min() || row.Roll > t.Dice.Max() {
			add(Error, "roll %d can't happen with %s (%d-%d)", row.Roll, t.Dice, t.Dice.Min(), t.Dice.Max())
		}
	}
	for r := t.Dice.Min(); r <= t.Dice.Max(); r++ {
		if !have[r] {
			add(Error, "no row for roll %d", r)
		}
	}

	// odds columns
	mixed := false
	badOrder := false
	sameOdds := map[int]bool{} // column index -> same odds as the one before
	for i := 1; i < len(t.Odds); i++ {
		a, b := t.Odds[i-1], t.Odds[i]
		if a.Diff != b.Diff {
			if !mixed {
				add(Error, "odds columns mix ratios and differentials (%s, %s)", a.Label, b.Label)
			}
			mixed = true
			badOrder = true
			continue
		}
		if a.Value == b.Value {
			add(Warning, "columns %s and %s are the same odds", a.Label, b.Label)
			sameOdds[i] = true
		} else if b.Value < a.Value {
			add(Error, "odds columns out of order: %s comes before %s", a.Label, b.Label)
			badOrder = true
		}
	}

	// better odds should never be worse for the attacker, row by row
	// (pointless if the columns aren't in order to begin with)
	for _, row := range t.Rows {
		if badOrder {
			break
		}
		for j := 1; j < len(row.Cells); j++ {
			if Score(row.Cells[j]) < Score(row.Cells[j-1]) {
				add(Warning, "roll %d: %s (%s) is worse for the attacker than %s (%s)",
					row.Roll, t.Odds[j].Label, row.Cells[j], t.Odds[j-1].Label, row.Cells[j-1])
			}
		}
	}

	// columns should be monotone in the roll one way or the other
	for j := range t.Odds {
		up, down := true, true
		for i := 1; i < len(t.Rows); i++ {
			prev, cur := Score(t.Rows[i-1].Cells[j]), Score(t.Rows[i].Cells[j])
			if cur < prev {
				up = false
			}
			if cur > prev {
				down = false
			}
		}
		if !up && !down {
			add(Warning, "column %s isn't monotone in the roll", t.Odds[j].Label)
		}
	}

	// identical neighbouring columns (whole column, not just one cell)
	for j := 1; j < len(t.Odds); j++ {
		if sameOdds[j] {
			continue // already said so above
		}
		same := true
		for _, row := range t.Rows {
			if !row.Cells[j].Equal(row.Cells[j-1]) {
				same = false
				break
			}
		}
		if same {
			add(Warning, "columns %s and %s give identical results", t.Odds[j-1].Label, t.Odds[j].Label)
		}
	}
	return out
}
