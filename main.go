package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Gorkem5/crt-convert/internal/analyze"
	"github.com/Gorkem5/crt-convert/internal/format"
	"github.com/Gorkem5/crt-convert/internal/table"
)

const usage = `crt-convert - combat results table converter

usage:
  crt-convert convert [-from fmt] [-to fmt] [-o file] [-collapse] [file]
  crt-convert roundtrip file...
  crt-convert check [-strict] file...
  crt-convert stats file...

formats: text (.crt), csv, json, md
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "convert":
		err = runConvert(os.Args[2:])
	case "roundtrip":
		err = runRoundtrip(os.Args[2:])
	case "check":
		err = runCheck(os.Args[2:])
	case "stats":
		err = runStats(os.Args[2:])
	case "-h", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "crt-convert:", err)
		os.Exit(1)
	}
}

// load reads a table from a path ("" or "-" means stdin).
func load(path, fromName string) (*table.Table, error) {
	return loadFrom(os.Stdin, path, fromName)
}

func loadFrom(stdin io.Reader, path, fromName string) (*table.Table, error) {
	var f format.Format
	var err error
	if fromName != "" {
		f, err = format.ByName(fromName)
	} else if path == "" || path == "-" {
		err = fmt.Errorf("reading stdin needs -from")
	} else {
		f, err = format.ByPath(path)
	}
	if err != nil {
		return nil, err
	}
	r := stdin
	label := "<stdin>"
	if path != "" && path != "-" {
		file, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		r = file
		label = path
	}
	t, err := f.Read(r)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", label, err)
	}
	return t, nil
}

func runConvert(args []string) error {
	fs := flag.NewFlagSet("convert", flag.ContinueOnError)
	from := fs.String("from", "", "input format (default: guess from extension)")
	to := fs.String("to", "", "output format (default: guess from -o)")
	out := fs.String("o", "", "output file (default: stdout)")
	collapse := fs.Bool("collapse", false, "text output: merge identical neighbouring rolls into ranges")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 1 {
		return fmt.Errorf("convert takes at most one input file")
	}
	path := fs.Arg(0)

	t, err := load(path, *from)
	if err != nil {
		return err
	}

	var wf format.Format
	if *to != "" {
		wf, err = format.ByName(*to)
	} else if *out != "" {
		wf, err = format.ByPath(*out)
	} else {
		err = fmt.Errorf("need -to or -o")
	}
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	if *collapse {
		if wf.Name != "text" {
			return fmt.Errorf("-collapse only works with text output")
		}
		err = format.WriteTextCollapsed(&buf, t)
	} else {
		err = wf.Write(&buf, t)
	}
	if err != nil {
		return err
	}
	if *out == "" {
		_, err = os.Stdout.Write(buf.Bytes())
		return err
	}
	return os.WriteFile(*out, buf.Bytes(), 0o644)
}

func runStats(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("stats needs at least one file")
	}
	for i, path := range args {
		t, err := load(path, "")
		if err != nil {
			return err
		}
		if i > 0 {
			fmt.Println()
		}
		if err := analyze.WriteStats(os.Stdout, t); err != nil {
			return err
		}
	}
	return nil
}

func runCheck(args []string) error {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	strict := fs.Bool("strict", false, "treat warnings as errors")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return fmt.Errorf("check needs at least one file")
	}
	bad := 0
	for _, path := range fs.Args() {
		t, err := load(path, "")
		if err != nil {
			fmt.Printf("%s: error: %v\n", path, err)
			bad++
			continue
		}
		issues := analyze.Check(t)
		failed := false
		for _, is := range issues {
			fmt.Printf("%s: %s: %s\n", path, is.Sev, is.Msg)
			if is.Sev == analyze.Error || *strict {
				failed = true
			}
		}
		if failed {
			bad++
		}
	}
	if bad > 0 {
		return fmt.Errorf("%d file(s) with problems", bad)
	}
	return nil
}

// TODO: roundtrip only goes through the model, it'd be nice to also check
// format A -> format B -> format A on the raw bytes.
func runRoundtrip(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("roundtrip needs at least one file")
	}
	failed := 0
	for _, path := range args {
		t, err := load(path, "")
		if err != nil {
			fmt.Printf("FAIL %s: %v\n", path, err)
			failed++
			continue
		}
		bad := false
		for _, f := range format.All {
			var buf bytes.Buffer
			if err := f.Write(&buf, t); err != nil {
				fmt.Printf("FAIL %s via %s: write: %v\n", path, f.Name, err)
				bad = true
				continue
			}
			back, err := f.Read(&buf)
			if err != nil {
				fmt.Printf("FAIL %s via %s: read: %v\n", path, f.Name, err)
				bad = true
				continue
			}
			if d := t.Diff(back); d != "" {
				fmt.Printf("FAIL %s via %s: %s\n", path, f.Name, d)
				bad = true
			}
		}
		if bad {
			failed++
		} else {
			fmt.Printf("ok   %s\n", path)
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d file(s) failed", failed)
	}
	return nil
}
