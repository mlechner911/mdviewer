package de

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mlechner911/mdviewer/mlcext"
)

// TestSentences: every sentence of mlcext.Codes() has a German one that
// names exactly the same values, and there is no German sentence left over.
func TestSentences(t *testing.T) {
	known := map[string]bool{}
	for _, c := range mlcext.Codes() {
		key := c.Code + "/" + c.Variant
		known[key] = true
		german, ok := Message(c.Code, c.Variant)
		if !ok {
			t.Errorf("%s: no German sentence", key)
			continue
		}
		for _, p := range c.Params {
			if en, de := strings.Contains(c.Message, "{"+p+"}"), strings.Contains(german, "{"+p+"}"); en != de {
				t.Errorf("%s: {%s} in the English sentence: %v, in the German: %v", key, p, en, de)
			}
		}
	}
	for key := range sentences {
		if !known[key] {
			t.Errorf("%s: German sentence without an entry in mlcext.Codes()", key)
		}
	}
}

// TestText: the findings of the checker's own documents come out German,
// with every value filled in.
func TestText(t *testing.T) {
	files, err := filepath.Glob("../../testdata/codes/*.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("no documents in testdata/codes: %v", err)
	}
	for _, file := range files {
		md, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range mlcext.Check(string(md), mlcext.Options{RequireHeader: true, PDF: true}) {
			got := Text(d)
			if got == d.Message {
				t.Errorf("%s %s: still English: %s", filepath.Base(file), d.Code, got)
			}
			for name := range d.Params {
				if name != "variant" && strings.Contains(got, "{"+name+"}") {
					t.Errorf("%s %s: {%s} not filled in: %s", filepath.Base(file), d.Code, name, got)
				}
			}
		}
	}
}

func TestTextShowsValuesTheGermanWay(t *testing.T) {
	ds := mlcext.Check("---\ndoc_id: FB-QM-001\nversion: \"1\"\n---\n\n[@#dup ____] [@#dup]\n\n[@#haken ✔ ⇒ ____]\n", mlcext.Options{})
	var kind, glyph string
	for _, d := range Diagnostics(ds) {
		switch d.Code {
		case "field-duplicate-conflict":
			kind = d.Message
		case "pdf-field-glyph-missing":
			glyph = d.Message
		}
	}
	if kind != "Feldname `dup` steht für ein Textfeld (Zeile 6) und ein Ankreuzfeld: Ein doppelter Name braucht dieselbe Feldart." {
		t.Errorf("kind: %s", kind)
	}
	if !strings.Contains(glyph, "„✔“, „⇒“ fehlt") {
		t.Errorf("glyphs: %s", glyph)
	}
}

func TestUnknownCodeKeepsTheMessage(t *testing.T) {
	d := mlcext.Diagnostic{Code: "new-rule", Message: "A new rule."}
	if got := Text(d); got != "A new rule." {
		t.Errorf("unknown code: %s", got)
	}
	e := mlcext.FieldError{Code: "field-unclosed", Message: "x"}
	if got := FieldErrorText(e); got != "`[@` ohne schließendes `]`." {
		t.Errorf("field error: %s", got)
	}
}

// TestWording is run with GERMAN_DUMP=<file> to write every German sentence
// of the documents in testdata/codes, for a comparison across a change.
func TestWording(t *testing.T) {
	out := os.Getenv("GERMAN_DUMP")
	if out == "" {
		t.Skip("GERMAN_DUMP not set")
	}
	var b strings.Builder
	files, _ := filepath.Glob("../../testdata/codes/*.md")
	for _, file := range files {
		md, _ := os.ReadFile(file)
		for _, d := range mlcext.Check(string(md), mlcext.Options{RequireHeader: true, PDF: true}) {
			b.WriteString(filepath.Base(file) + " " + d.Code + " | " + Text(d) + "\n")
		}
	}
	if err := os.WriteFile(out, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}
