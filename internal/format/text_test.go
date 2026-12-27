package format

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Gorkem5/crt-convert/internal/table"
)

func loadText(t *testing.T, name string) *table.Table {
	t.Helper()
	f, err := os.Open(filepath.Join("..", "..", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	tb, err := ReadText(f)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return tb
}

func TestReadTextBastogne(t *testing.T) {
	tb := loadText(t, "bastogne.crt")
	if tb.Name != "Bastogne Winter CRT" {
		t.Errorf("name = %q", tb.Name)
	}
	if len(tb.Odds) != 6 || len(tb.Rows) != 6 {
		t.Fatalf("shape %dx%d", len(tb.Rows), len(tb.Odds))
	}
	if got := tb.Cell(3, 0).String(); got != "A1/AR" {
		t.Errorf("3 @ 1:2 = %s", got)
	}
	if got := tb.Cell(6, 5).String(); got != "DE" {
		t.Errorf("6 @ 5:1 = %s", got)
	}
}

func TestReadTextRanges(t *testing.T) {
	tb := loadText(t, "skirmish.crt")
	if len(tb.Rows) != 11 {
		t.Fatalf("expected 11 rolls, got %d", len(tb.Rows))
	}
	if !tb.Cell(4, 2).Equal(tb.Cell(5, 2)) {
		t.Error("4 and 5 should be identical (range)")
	}
}

func TestReadTextErrors(t *testing.T) {
	bad := map[string]string{
		"no dice":       "odds: 1:1\n1 | AE\n",
		"row first":     "dice: 1d6\n1 | AE\n",
		"short row":     "dice: 1d6\nodds: 1:1 2:1\n1 | AE\n",
		"dup roll":      "dice: 1d6\nodds: 1:1\n1 | AE\n1 | DE\n",
		"bad result":    "dice: 1d6\nodds: 1:1\n1 | ZZ\n",
		"bad range":     "dice: 1d6\nodds: 1:1\n3-1 | AE\n",
		"unknown field": "dice: 1d6\nodds: 1:1\nfoo: bar\n",
	}
	for name, src := range bad {
		if _, err := ReadText(strings.NewReader(src)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestReadTextPipeInName(t *testing.T) {
	tb, err := ReadText(strings.NewReader("name: Hex | Area CRT\ndice: 1d6\nodds: 1:1\n1 | AE\n"))
	if err != nil {
		t.Fatal(err)
	}
	if tb.Name != "Hex | Area CRT" {
		t.Errorf("name = %q", tb.Name)
	}
}

func TestReadTextCRLF(t *testing.T) {
	src := "name: X\r\ndice: 1d6\r\nodds: 1:1 2:1\r\n1 | AE | DR\r\n"
	tb, err := ReadText(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if tb.Name != "X" || tb.Cell(1, 1).String() != "DR" {
		t.Errorf("got %q / %v", tb.Name, tb.Cell(1, 1))
	}
}

func TestWriteTextCollapsed(t *testing.T) {
	src := "dice: 1d6\nodds: 1:1 2:1\n1 | NE | DR\n2 | AR | DR\n3 | AR | DR\n4 | AR | DR\n5 | AR | D1\n6 | AR | D1\n"
	tb, err := ReadText(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := WriteTextCollapsed(&buf, tb); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"\n2-4   |", "\n5-6   |", "\n1     |"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	back, err := ReadText(strings.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if d := tb.Diff(back); d != "" {
		t.Errorf("collapse changed the table: %s", d)
	}
}

func TestCollapseKeepsGaps(t *testing.T) {
	// 1 and 3 are equal but 2 is something else, so no range
	tb, _ := ReadText(strings.NewReader("dice: 1d6\nodds: 1:1\n1 | NE\n2 | DR\n3 | NE\n"))
	var buf bytes.Buffer
	WriteTextCollapsed(&buf, tb)
	if strings.Contains(buf.String(), "-") {
		t.Errorf("unexpected range:\n%s", buf.String())
	}
	// missing roll 2 between two equal rows: not a range either
	tb, _ = ReadText(strings.NewReader("dice: 1d6\nodds: 1:1\n1 | NE\n3 | NE\n"))
	buf.Reset()
	WriteTextCollapsed(&buf, tb)
	if strings.Contains(buf.String(), "1-3") {
		t.Errorf("range across a missing roll:\n%s", buf.String())
	}
}

func TestTextRoundTrip(t *testing.T) {
	for _, name := range []string{"bastogne.crt", "skirmish.crt"} {
		a := loadText(t, name)
		var buf bytes.Buffer
		if err := WriteText(&buf, a); err != nil {
			t.Fatal(err)
		}
		b, err := ReadText(&buf)
		if err != nil {
			t.Fatalf("%s: reread: %v", name, err)
		}
		if !a.Equal(b) {
			t.Errorf("%s: not equal after round trip", name)
		}
	}
}
