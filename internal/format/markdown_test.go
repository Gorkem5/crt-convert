package format

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadMarkdownHandWritten(t *testing.T) {
	f, err := os.Open(filepath.Join("..", "..", "testdata", "ambush.md"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	tb, err := ReadMarkdown(f)
	if err != nil {
		t.Fatal(err)
	}
	if tb.Name != "Ambush CRT (house rules v2)" {
		t.Errorf("name = %q", tb.Name)
	}
	if len(tb.Odds) != 3 || len(tb.Rows) != 6 {
		t.Fatalf("shape %dx%d", len(tb.Rows), len(tb.Odds))
	}
	if tb.Cell(3, 0).String() != "NE" {
		t.Errorf("backticks not stripped: %v", tb.Cell(3, 0))
	}
}

func TestMarkdownErrors(t *testing.T) {
	bad := map[string]string{
		"no dice":   "| Roll | 1:1 |\n|---|---|\n| 1 | AE |\n",
		"no header": "Dice: 1d6\n| Foo | 1:1 |\n|---|---|\n| 1 | AE |\n",
		"no rows":   "Dice: 1d6\n| Roll | 1:1 |\n|---|---|\n",
		"short":     "Dice: 1d6\n| Roll | 1:1 | 2:1 |\n|---|---|---|\n| 1 | AE |\n",
	}
	for name, src := range bad {
		if _, err := ReadMarkdown(strings.NewReader(src)); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}
