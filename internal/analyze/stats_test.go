package analyze

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestStats1d6(t *testing.T) {
	tb := mustText(t, "dice: 1d6\nodds: 1:1 2:1\n1-3 | NE | AR\n4-5 | D1 | D2/DR\n6 | DE | DE\n")
	st := Stats(tb)
	if len(st) != 2 {
		t.Fatalf("got %d columns", len(st))
	}
	c := st[0]
	if !near(c.PDefElim, 1.0/6) {
		t.Errorf("P(DE) = %v", c.PDefElim)
	}
	if !near(c.DefSteps, 2.0/6) {
		t.Errorf("E[def] = %v", c.DefSteps)
	}
	if !near(c.PNoEffect, 0.5) {
		t.Errorf("P(NE) = %v", c.PNoEffect)
	}
	if !near(c.Covered, 1) {
		t.Errorf("covered = %v", c.Covered)
	}
	c = st[1]
	if !near(c.PAttRet, 0.5) || !near(c.PDefRet, 2.0/6) || !near(c.DefSteps, 4.0/6) {
		t.Errorf("column 2: %+v", c)
	}
}

func TestStats2d6Exchange(t *testing.T) {
	tb := mustText(t, "dice: 2d6\nodds: 0\n2-6 | NE\n7 | EX2\n8-12 | NE\n")
	c := Stats(tb)[0]
	// 6/36 chance of a 7, exchange of 2 steps each way
	if !near(c.AttSteps, 2*6.0/36) || !near(c.DefSteps, 2*6.0/36) {
		t.Errorf("exchange: att %v def %v", c.AttSteps, c.DefSteps)
	}
}

func TestStatsMissingRows(t *testing.T) {
	tb := mustText(t, "dice: 1d6\nodds: 1:1\n1-3 | NE\n")
	c := Stats(tb)[0]
	if !near(c.Covered, 0.5) {
		t.Errorf("covered = %v", c.Covered)
	}
	var buf bytes.Buffer
	if err := WriteStats(&buf, tb); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "only 50.0%") {
		t.Errorf("no incomplete warning:\n%s", buf.String())
	}
}

func TestStatsScoreIncreasesOnSamples(t *testing.T) {
	for _, name := range []string{"bastogne.crt", "skirmish.crt"} {
		st := Stats(sample(t, name))
		for i := 1; i < len(st); i++ {
			if st[i].Score <= st[i-1].Score {
				t.Errorf("%s: %s doesn't beat %s", name, st[i].Odds, st[i-1].Odds)
			}
		}
	}
}
