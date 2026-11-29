package mlcext

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// germanOnly are the sentences whose German text shows a value in another
// form than the raw one (a kind as "ein Textfeld", characters in quotes).
var germanOnly = map[string]bool{
	"field-duplicate-conflict/kind": true, "field-duplicate-conflict/pattern": true, "pdf-field-glyph-missing/": true,
}

// TestCodes: every finding of the documents in testdata/codes is a sentence
// of Codes() with exactly its params, the German message is the sentence
// filled with them (so a host can build its own the same way), and every
// sentence of the catalog occurs: a new one needs a document there.
func TestCodes(t *testing.T) {
	infos := map[string]CodeInfo{}
	variants := map[string][]string{}
	for _, c := range Codes() {
		key := c.Code + "/" + c.Variant
		if _, twice := infos[key]; twice {
			t.Errorf("%s is listed twice", key)
		}
		infos[key] = c
		variants[c.Code] = append(variants[c.Code], c.Variant)
	}
	for code, vs := range variants {
		if len(vs) > 1 && slices.Contains(vs, "") {
			t.Errorf("%s: a code with several sentences needs a variant for each", code)
		}
	}

	files, err := filepath.Glob("testdata/codes/*.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("no documents in testdata/codes: %v", err)
	}
	seen := map[string]bool{}
	for _, file := range files {
		md, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range Check(string(md), Options{RequireHeader: true, PDF: true}) {
			key := d.Code + "/" + d.Params["variant"]
			info, ok := infos[key]
			if !ok {
				t.Errorf("%s: %s is not in Codes()", filepath.Base(file), key)
				continue
			}
			seen[key] = true
			var names, pairs []string
			for name, value := range d.Params {
				if name != "variant" {
					names = append(names, name)
					pairs = append(pairs, "{"+name+"}", value)
				}
			}
			slices.Sort(names)
			if want := slices.Sorted(slices.Values(info.Params)); !slices.Equal(names, want) {
				t.Errorf("%s: params %v, Codes() says %v", key, names, want)
			}
			if got := strings.NewReplacer(pairs...).Replace(info.Message); got != d.Message && !germanOnly[key] {
				t.Errorf("%s: message %q, built from Codes() %q", key, d.Message, got)
			}
		}
	}
	for key := range infos {
		if !seen[key] {
			t.Errorf("%s: no document in testdata/codes produces it", key)
		}
	}
}

func TestFieldErrorParams(t *testing.T) {
	_, errs := ExtractFields("[@#datum TT.MM.JJJJ=01\\.01\\.20261]")
	if len(errs) != 1 || errs[0].Params["limit"] != "10" || errs[0].Params["pattern"] != "TT.MM.JJJJ" {
		t.Errorf("field error params: %+v", errs)
	}
}

func TestDiagnosticParamsRaw(t *testing.T) {
	ds := Check("---\ndoc_id: FB-QM-001\nversion: \"1\"\nfoo: 1\n---\n\n[@#dup ____] [@#dup]\n", Options{})
	if d := findCode(ds, "frontmatter-unknown-key"); d == nil || d.Params["key"] != "foo" || !strings.HasPrefix(d.Params["allowed"], "doc_id, version, ") {
		t.Errorf("unknown key: %+v", d)
	}
	// The kind is the raw word, the German sentence has its own.
	if d := findCode(ds, "field-duplicate-conflict"); d == nil || d.Params["variant"] != "kind" || d.Params["first_kind"] != "text" || d.Params["kind"] != "check" || !strings.Contains(d.Message, "ein Ankreuzfeld") {
		t.Errorf("duplicate conflict: %+v", d)
	}
}

func findCode(ds []Diagnostic, code string) *Diagnostic {
	for i := range ds {
		if ds[i].Code == code {
			return &ds[i]
		}
	}
	return nil
}
