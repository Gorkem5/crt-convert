package analyze

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/Gorkem5/crt-convert/internal/table"
)

type ColumnStats struct {
	Odds      string
	AttSteps  float64 // expected attacker step losses (A<n> and EX)
	DefSteps  float64
	PAttElim  float64
	PDefElim  float64
	PAttRet   float64
	PDefRet   float64
	PNoEffect float64
	Score     float64 // expected Score()
	Covered   float64 // total probability of the rolls that have a row
}

// Stats works out the per column expectations using the dice distribution.
// Rolls that don't exist in the table are simply left out, Covered says how
// much probability that leaves.
func Stats(t *table.Table) []ColumnStats {
	dist := t.Dice.Dist()
	out := make([]ColumnStats, len(t.Odds))
	for j, o := range t.Odds {
		cs := ColumnStats{Odds: o.Label}
		for _, row := range t.Rows {
			if row.Roll < 0 || row.Roll >= len(dist) {
				continue
			}
			p := dist[row.Roll]
			cell := row.Cells[j]
			cs.Covered += p
			a, d := Losses(cell)
			cs.AttSteps += p * float64(a)
			cs.DefSteps += p * float64(d)
			ae, de := Elims(cell)
			if ae {
				cs.PAttElim += p
			}
			if de {
				cs.PDefElim += p
			}
			for _, tok := range cell {
				switch tok.Code {
				case "AR":
					cs.PAttRet += p
				case "DR":
					cs.PDefRet += p
				case "NE":
					cs.PNoEffect += p
				}
			}
			cs.Score += p * Score(cell)
		}
		out[j] = cs
	}
	return out
}

func WriteStats(w io.Writer, t *table.Table) error {
	title := t.Name
	if title == "" {
		title = "(unnamed)"
	}
	fmt.Fprintf(w, "%s, %s\n\n", title, t.Dice)
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(tw, "odds\tatt steps\tdef steps\tP(AE)\tP(DE)\tP(AR)\tP(DR)\tP(NE)\tscore\tstep\t")
	all := Stats(t)
	cover := all[0].Covered // same for every column
	prev := 0.0
	for i, cs := range all {
		step := ""
		if i > 0 {
			step = fmt.Sprintf("%+.2f", cs.Score-prev)
		}
		prev = cs.Score
		fmt.Fprintf(tw, "%s\t%.2f\t%.2f\t%s\t%s\t%s\t%s\t%s\t%+.2f\t%s\t\n",
			cs.Odds, cs.AttSteps, cs.DefSteps,
			pct(cs.PAttElim), pct(cs.PDefElim), pct(cs.PAttRet), pct(cs.PDefRet), pct(cs.PNoEffect),
			cs.Score, step)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if cover < 0.9999 {
		fmt.Fprintf(w, "\nnote: only %.1f%% of the rolls have a row, numbers are incomplete\n", cover*100)
	}
	return nil
}

func pct(p float64) string {
	return fmt.Sprintf("%.1f%%", p*100)
}
