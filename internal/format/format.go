package format

import (
	"bufio"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/Gorkem5/crt-convert/internal/table"
)

type Format struct {
	Name  string
	Exts  []string
	Read  func(io.Reader) (*table.Table, error)
	Write func(io.Writer, *table.Table) error
}

var All = []Format{
	{Name: "text", Exts: []string{".crt", ".txt"}, Read: ReadText, Write: WriteText},
	{Name: "csv", Exts: []string{".csv"}, Read: ReadCSV, Write: WriteCSV},
	{Name: "json", Exts: []string{".json"}, Read: ReadJSON, Write: WriteJSON},
	{Name: "md", Exts: []string{".md", ".markdown"}, Read: ReadMarkdown, Write: WriteMarkdown},
}

func ByName(name string) (Format, error) {
	name = strings.ToLower(name)
	for _, f := range All {
		if f.Name == name {
			return f, nil
		}
	}
	return Format{}, fmt.Errorf("unknown format %q", name)
}

func ByPath(path string) (Format, error) {
	ext := strings.ToLower(filepath.Ext(path))
	for _, f := range All {
		for _, e := range f.Exts {
			if e == ext {
				return f, nil
			}
		}
	}
	return Format{}, fmt.Errorf("can't guess the format of %q, use -from/-to", path)
}

// skipBOM drops a leading UTF-8 byte order mark (Excel and Notepad add one).
func skipBOM(r io.Reader) io.Reader {
	br := bufio.NewReader(r)
	if b, err := br.Peek(3); err == nil && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		br.Discard(3)
	}
	return br
}

// build assembles a table from the pieces the structured formats give us.
func build(name, dice string, odds []string) (*table.Table, error) {
	d, err := table.ParseDice(dice)
	if err != nil {
		return nil, err
	}
	t := &table.Table{Name: name, Dice: d}
	for _, s := range odds {
		o, err := table.ParseOdds(s)
		if err != nil {
			return nil, err
		}
		t.Odds = append(t.Odds, o)
	}
	return t, nil
}
