package table

import (
	"math"
	"testing"
)

func TestParseCell(t *testing.T) {
	cases := map[string]string{
		"dr":     "DR",
		"A1/DR":  "A1/DR",
		" ex ":   "EX",
		"EX1":    "EX",
		"ex2":    "EX2",
		"-":      "NE",
		"d2/ar":  "D2/AR",
	}
	for in, want := range cases {
		c, err := ParseCell(in)
		if err != nil {
			t.Errorf("%q: %v", in, err)
			continue
		}
		if c.String() != want {
			t.Errorf("%q -> %q, want %q", in, c.String(), want)
		}
	}
}

func TestParseCellErrors(t *testing.T) {
	for _, in := range []string{"XX", "A", "A0", "EX0", "NE/DR", "D-1", "DR/", "/AE"} {
		if _, err := ParseCell(in); err == nil {
			t.Errorf("%q should fail", in)
		}
	}
}

func TestDice(t *testing.T) {
	d, err := ParseDice("2d6")
	if err != nil {
		t.Fatal(err)
	}
	if d.Min() != 2 || d.Max() != 12 {
		t.Fatalf("range %d-%d", d.Min(), d.Max())
	}
	dist := d.Dist()
	if math.Abs(dist[7]-6.0/36) > 1e-9 {
		t.Errorf("P(7) = %v", dist[7])
	}
	sum := 0.0
	for _, p := range dist {
		sum += p
	}
	if math.Abs(sum-1) > 1e-9 {
		t.Errorf("sum = %v", sum)
	}
	if _, err := ParseDice("99999d99999"); err == nil {
		t.Error("huge dice should fail")
	}
	d, _ = ParseDice("d10")
	if d.N != 1 || d.Sides != 10 {
		t.Errorf("d10 parsed as %v", d)
	}
}

func TestParseOdds(t *testing.T) {
	o, err := ParseOdds("3:1")
	if err != nil || o.Value != 3 || o.Diff {
		t.Errorf("3:1 -> %+v %v", o, err)
	}
	o, _ = ParseOdds("1:2")
	if o.Value != 0.5 {
		t.Errorf("1:2 -> %v", o.Value)
	}
	o, _ = ParseOdds("-3")
	if !o.Diff || o.Value != -3 {
		t.Errorf("-3 -> %+v", o)
	}
	if _, err := ParseOdds("0:1"); err == nil {
		t.Error("0:1 should fail")
	}
}
