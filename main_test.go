package main

import (
	"os"
	"path/filepath"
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

func TestRoundtripBadFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "broken.crt")
	os.WriteFile(p, []byte("dice: 1d6\nodds: 1:1\n1 | QQ\n"), 0o644)
	if err := runRoundtrip([]string{p}); err == nil {
		t.Error("broken file should fail")
	}
}
