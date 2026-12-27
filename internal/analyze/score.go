package analyze

import "github.com/Gorkem5/crt-convert/internal/table"

// Rough "how good is this for the attacker" values. Nothing scientific,
// just enough to order results. Tune the numbers if your game disagrees.
const (
	scoreElim    = 6.0 // AE / DE
	scoreRetreat = 1.0 // AR / DR
	scoreStep    = 2.0 // per step lost
)

// TODO: make the weights configurable per game (flag or header in the file).

// Score is positive when the result favours the attacker.
func Score(c table.Cell) float64 {
	s := 0.0
	for _, t := range c {
		switch t.Code {
		case "DE":
			s += scoreElim
		case "AE":
			s -= scoreElim
		case "DR":
			s += scoreRetreat
		case "AR":
			s -= scoreRetreat
		case "D":
			s += scoreStep * float64(t.N)
		case "A":
			s -= scoreStep * float64(t.N)
		}
		// EX hurts both sides equally, counts as 0
	}
	return s
}

// Losses returns step losses for (attacker, defender). Eliminations are
// reported separately by Elims, they don't have a step count.
func Losses(c table.Cell) (att, def int) {
	for _, t := range c {
		switch t.Code {
		case "A":
			att += t.N
		case "D":
			def += t.N
		case "EX":
			att += t.N
			def += t.N
		}
	}
	return
}

func Elims(c table.Cell) (attElim, defElim bool) {
	for _, t := range c {
		switch t.Code {
		case "AE":
			attElim = true
		case "DE":
			defElim = true
		}
	}
	return
}
