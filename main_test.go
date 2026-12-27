package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConvertChain(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join("testdata", "skirmish.crt")
	steps := []string{"s.csv", "s.json", "s.md", "s2.crt"}
	prev := src
	for _, name := range steps {
		out := filepath.Join(dir, name)
		if err := runConvert([]string{"-o", out, prev}); err != nil {
			t.Fatalf("convert to %s: %v", name, err)
		}
		prev = out
	}
	a, err := load(src, "")
	if err != nil {
		t.Fatal(err)
	}
	b, err := load(prev, "")
	if err != nil {
		t.Fatal(err)
	}
	if d := a.Diff(b); d != "" {
		t.Errorf("chain changed the table: %s", d)
	}
}

func TestConvertCollapse(t *testing.T) {
	out := filepath.Join(t.TempDir(), "c.crt")
	if err := runConvert([]string{"-collapse", "-o", out, filepath.Join("testdata", "skirmish.crt")}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "4-5") || !strings.Contains(string(got), "9-10") {
		t.Errorf("expected ranges in:\n%s", got)
	}
	if err := runConvert([]string{"-collapse", "-to", "json", filepath.Join("testdata", "skirmish.crt")}); err == nil {
		t.Error("-collapse with json should be refused")
	}
}

func TestConvertNeedsTarget(t *testing.T) {
	if err := runConvert([]string{filepath.Join("testdata", "bastogne.crt")}); err == nil {
		t.Error("should complain about missing -to")
	}
}

func TestConvertBadExtension(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "table.dat")
	if err := os.WriteFile(p, []byte("dice: 1d6\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runConvert([]string{"-to", "json", p}); err == nil {
		t.Error("unknown extension should need -from")
	}
}

func TestLoadStdin(t *testing.T) {
	src := strings.NewReader("{\"dice\":\"1d6\",\"odds\":[\"1:1\"],\"rows\":[{\"roll\":1,\"results\":[\"DR\"]}]}")
	tb, err := loadFrom(src, "-", "json")
	if err != nil {
		t.Fatal(err)
	}
	if tb.Cell(1, 0).String() != "DR" {
		t.Errorf("got %v", tb.Cell(1, 0))
	}
	if _, err := loadFrom(strings.NewReader("x"), "", ""); err == nil {
		t.Error("stdin without -from should fail")
	}
	_, err = loadFrom(strings.NewReader("nope"), "", "json")
	if err == nil || !strings.HasPrefix(err.Error(), "<stdin>:") {
		t.Errorf("error should mention <stdin>: %v", err)
	}
}

func TestRoundtripCommand(t *testing.T) {
	err := runRoundtrip([]string{
		filepath.Join("testdata", "bastogne.crt"),
		filepath.Join("testdata", "skirmish.crt"),
		filepath.Join("testdata", "ambush.md"),
	})
	if err != nil {
		t.Errorf("roundtrip: %v", err)
	}
}

func TestCheckCommand(t *testing.T) {
	if err := runCheck([]string{filepath.Join("testdata", "bastogne.crt")}); err != nil {
		t.Errorf("clean table failed: %v", err)
	}
	if err := runCheck([]string{filepath.Join("testdata", "sloppy.crt")}); err == nil {
		t.Error("sloppy table should fail")
	}
	// a table that only has warnings passes normally but not with -strict
	warny := filepath.Join(t.TempDir(), "w.crt")
	src := "dice: 1d2\nodds: 1:1 2:1\n1 | NE | NE\n2 | DR | DR\n"
	if err := os.WriteFile(warny, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runCheck([]string{warny}); err != nil {
		t.Errorf("warnings only should pass: %v", err)
	}
	if err := runCheck([]string{"-strict", warny}); err == nil {
		t.Error("-strict should fail on warnings")
	}
	if err := runCheck(nil); err == nil {
		t.Error("no files should be an error")
	}
}

func TestStatsCommand(t *testing.T) {
	if err := runStats([]string{filepath.Join("testdata", "skirmish.crt")}); err != nil {
		t.Error(err)
	}
	if err := runStats(nil); err == nil {
		t.Error("no files should fail")
	}
}

func TestRoundtripBadFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "broken.crt")
	os.WriteFile(p, []byte("dice: 1d6\nodds: 1:1\n1 | QQ\n"), 0o644)
	if err := runRoundtrip([]string{p}); err == nil {
		t.Error("broken file should fail")
	}
}
