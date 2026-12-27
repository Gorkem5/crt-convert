package analyze

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Gorkem5/crt-convert/internal/format"
	"github.com/Gorkem5/crt-convert/internal/table"
)

func mustText(t *testing.T, src string) *table.Table {
	t.Helper()
	tb, err := format.ReadText(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	return tb
}

func sample(t *testing.T, name string) *table.Table {
	t.Helper()
	f, err := os.Open(filepath.Join("..", "..", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	tb, err := format.ReadText(f)
	if err != nil {
		t.Fatal(err)
	}
	return tb
}

func hasIssue(issues []Issue, sev Severity, sub string) bool {
	for _, is := range issues {
		if is.Sev == sev && strings.Contains(is.Msg, sub) {
			return true
		}
	}
	return false
}

func TestSamplesAreClean(t *testing.T) {
	for _, name := range []string{"bastogne.crt", "skirmish.crt"} {
		issues := Check(sample(t, name))
		for _, is := range issues {
			t.Errorf("%s: %s: %s", name, is.Sev, is.Msg)
		}
	}
}

func TestMissingRoll(t *testing.T) {
	tb := mustText(t, "dice: 1d6\nodds: 1:1\n1 | AR\n2 | NE\n3 | NE\n4 | DR\n6 | DR\n")
	if !hasIssue(Check(tb), Error, "no row for roll 5") {
		t.Error("missing roll 5 not reported")
	}
}

func TestRollOutOfRange(t *testing.T) {
	tb := mustText(t, "dice: 1d6\nodds: 1:1\n1-6 | NE\n7 | DE\n")
	if !hasIssue(Check(tb), Error, "roll 7 can't happen") {
		t.Error("roll 7 not reported")
	}
}

func TestOddsOrder(t *testing.T) {
	tb := mustText(t, "dice: 1d2\nodds: 2:1 1:1\n1 | NE | NE\n2 | DR | NE\n")
	if !hasIssue(Check(tb), Error, "out of order") {
		t.Error("odds order not reported")
	}
}

func TestMixedOdds(t *testing.T) {
	tb := mustText(t, "dice: 1d2\nodds: 1:1 +1\n1 | NE | NE\n2 | DR | DR\n")
	if !hasIssue(Check(tb), Error, "mix ratios") {
		t.Error("mixed odds not reported")
	}
}

func TestNonMonotoneRow(t *testing.T) {
	tb := mustText(t, "dice: 1d2\nodds: 1:1 2:1 3:1\n1 | NE | AR | NE\n2 | DR | DR | D1\n")
	issues := Check(tb)
	if !hasIssue(issues, Warning, "roll 1: 2:1 (AR) is worse") {
		t.Errorf("row warning missing: %v", issues)
	}
}

func TestOutOfOrderSkipsRowWarnings(t *testing.T) {
	tb := mustText(t, "dice: 1d2\nodds: 2:1 1:1\n1 | DR | NE\n2 | DE | DR\n")
	for _, is := range Check(tb) {
		if is.Sev == Warning && strings.Contains(is.Msg, "worse for the attacker") {
			t.Errorf("unexpected: %s", is.Msg)
		}
	}
}

func TestSameOddsReportedOnce(t *testing.T) {
	tb := mustText(t, "dice: 1d2\nodds: 2:1 4:2\n1 | NE | NE\n2 | DR | DR\n")
	n := 0
	for _, is := range Check(tb) {
		if strings.Contains(is.Msg, "2:1") && strings.Contains(is.Msg, "4:2") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("same columns reported %d times", n)
	}
}

func TestIdenticalColumns(t *testing.T) {
	tb := mustText(t, "dice: 1d2\nodds: 1:1 2:1\n1 | NE | NE\n2 | DR | DR\n")
	if !hasIssue(Check(tb), Warning, "identical results") {
		t.Error("identical columns not reported")
	}
}

func TestScoreOrdering(t *testing.T) {
	order := []string{"AE", "A2", "A1/AR", "AR", "NE", "DR", "D1", "D1/DR", "DE"}
	prev := -100.0
	for _, s := range order {
		c, _ := table.ParseCell(s)
		sc := Score(c)
		if sc <= prev {
			t.Errorf("%s scores %v, not above previous %v", s, sc, prev)
		}
		prev = sc
	}
}
