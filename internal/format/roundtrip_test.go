package format

import (
	"bytes"
	"strings"
	"testing"
)

var samples = []string{"bastogne.crt", "skirmish.crt"}

// every format must give back an equal table
func TestRoundTripAllFormats(t *testing.T) {
	for _, s := range samples {
		orig := loadText(t, s)
		for _, f := range All {
			var buf bytes.Buffer
			if err := f.Write(&buf, orig); err != nil {
				t.Fatalf("%s/%s write: %v", s, f.Name, err)
			}
			back, err := f.Read(bytes.NewReader(buf.Bytes()))
			if err != nil {
				t.Fatalf("%s/%s read: %v\n%s", s, f.Name, err, buf.String())
			}
			if !orig.Equal(back) {
				t.Errorf("%s via %s: tables differ\n%s", s, f.Name, buf.String())
			}
		}
	}
}

// text -> csv -> json -> text, each step through the writer
func TestRoundTripChain(t *testing.T) {
	orig := loadText(t, "skirmish.crt")
	cur := orig
	for _, name := range []string{"csv", "json", "text"} {
		f, _ := ByName(name)
		var buf bytes.Buffer
		if err := f.Write(&buf, cur); err != nil {
			t.Fatal(err)
		}
		next, err := f.Read(&buf)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		cur = next
	}
	if !orig.Equal(cur) {
		t.Error("chain changed the table")
	}
}

// regression: Excel puts a BOM at the start of its csv export (#15)
func TestBOMIsIgnored(t *testing.T) {
	orig := loadText(t, "bastogne.crt")
	for _, f := range All {
		var buf bytes.Buffer
		buf.WriteString("\xEF\xBB\xBF")
		if err := f.Write(&buf, orig); err != nil {
			t.Fatal(err)
		}
		back, err := f.Read(&buf)
		if err != nil {
			t.Errorf("%s with BOM: %v", f.Name, err)
			continue
		}
		if d := orig.Diff(back); d != "" {
			t.Errorf("%s with BOM: %s", f.Name, d)
		}
	}
}

func TestByPath(t *testing.T) {
	f, err := ByPath("tables/FOO.CSV")
	if err != nil || f.Name != "csv" {
		t.Errorf("got %v %v", f.Name, err)
	}
	if _, err := ByPath("foo.xlsx"); err == nil {
		t.Error("xlsx shouldn't be known")
	}
}

func TestCSVErrors(t *testing.T) {
	bad := map[string]string{
		"no dice":    "roll,1:1\n1,AE\n",
		"no roll":    "# dice: 1d6\nfoo,1:1\n1,AE\n",
		"bad roll":   "# dice: 1d6\nroll,1:1\nx,AE\n",
		"ragged":     "# dice: 1d6\nroll,1:1,2:1\n1,AE\n",
		"empty body": "# dice: 1d6\n",
	}
	for name, src := range bad {
		if _, err := ReadCSV(strings.NewReader(src)); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestJSONOddities(t *testing.T) {
	bad := map[string]string{
		"no rows":    `{"dice":"1d6","odds":["1:1"],"rows":[]}`,
		"newline":    `{"name":"a\nb","dice":"1d6","odds":["1:1"],"rows":[{"roll":1,"results":["AE"]}]}`,
		"trailing":   `{"dice":"1d6","odds":["1:1"],"rows":[{"roll":1,"results":["AE"]}]} {}`,
	}
	for name, src := range bad {
		if _, err := ReadJSON(strings.NewReader(src)); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestJSONUnknownField(t *testing.T) {
	src := `{"dice":"1d6","odds":["1:1"],"rows":[{"roll":1,"results":["AE"]}],"colour":"red"}`
	if _, err := ReadJSON(strings.NewReader(src)); err == nil {
		t.Error("unknown field should be rejected")
	}
}
