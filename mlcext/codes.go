package mlcext

import (
	"slices"
	"strconv"
	"strings"
)

// CodeInfo describes one sentence of the checker: a code, for a code with
// several sentences the variant, and the values the sentence names.
type CodeInfo struct {
	Code string `json:"code"`
	// Variant tells the sentences of one code apart ("doc_id" and "version"
	// of "header-conflict"); empty for a code with one sentence. A finding
	// carries it as Params["variant"].
	Variant string `json:"variant,omitempty"`
	// Params are the keys of Diagnostic.Params, without "variant".
	Params []string `json:"params"`
	// Message is the English sentence with "{param}" for each value: the
	// model for a translation (German: package locale/de). Only "{param}"
	// of Params is a value, every other brace is text: "{{doc_id}}" stays,
	// "{{{name}}}" is the value in double braces.
	Message string `json:"message"`
}

// Codes lists every sentence the checker can report, ordered by code. A host
// that shows findings in its own language builds each sentence from
// Diagnostic.Code and Diagnostic.Params, and tests against this list that it
// has a text for every entry which names only these params; a new code then
// shows when the host raises the module version, not at a customer's.
func Codes() []CodeInfo {
	out := make([]CodeInfo, len(catalog))
	for i, c := range catalog {
		out[i] = CodeInfo{Code: c.code, Variant: c.variant, Params: slices.Clone(c.params), Message: c.english}
	}
	slices.SortStableFunc(out, func(a, b CodeInfo) int { return strings.Compare(a.Code, b.Code) })
	return out
}

// codeDef is one entry of the catalog (codes_en.go).
type codeDef struct {
	code, variant string
	params        []string
	english       string
}

var catalog []*codeDef

// def registers a sentence; params are the names of its values, separated
// by spaces.
func def(code, variant, params, english string) *codeDef {
	c := &codeDef{code: code, variant: variant, params: strings.Fields(params), english: english}
	if c.params == nil {
		c.params = []string{}
	}
	catalog = append(catalog, c)
	return c
}

// finding is a sentence with its values, not yet at a place.
type finding struct {
	def    *codeDef
	values []string // name, value pairs, raw
	shown  []string // name, value pairs as the English sentence shows them, where they differ
}

// with fills the values of the sentence: name, value pairs, raw.
func (c *codeDef) with(kv ...string) finding { return finding{def: c, values: kv} }

// show sets how a value reads in the English sentence when that is not the
// raw value ("a text field" for the kind "text").
func (f finding) show(kv ...string) finding {
	f.shown = kv
	return f
}

// params are the raw values, with the variant; nil when there are none.
func (f finding) params() map[string]string {
	if len(f.values) == 0 && f.def.variant == "" {
		return nil
	}
	p := make(map[string]string, len(f.values)/2+1)
	for i := 0; i+1 < len(f.values); i += 2 {
		p[f.values[i]] = f.values[i+1]
	}
	if f.def.variant != "" {
		p["variant"] = f.def.variant
	}
	return p
}

// message is the English sentence.
func (f finding) message() string {
	pairs := make([]string, 0, len(f.values)+len(f.shown))
	for _, kv := range [][]string{f.shown, f.values} { // the first match wins
		for i := 0; i+1 < len(kv); i += 2 {
			pairs = append(pairs, "{"+kv[i]+"}", kv[i+1])
		}
	}
	return strings.NewReplacer(pairs...).Replace(f.def.english)
}

func (f finding) diagnostic(line, col int, sev Severity) Diagnostic {
	return Diagnostic{Line: line, Col: col, Severity: sev, Code: f.def.code, Params: f.params(), Message: f.message()}
}

// err is the finding as an error (its English sentence), for rules that are
// also checked outside a document, such as a schema file.
func (f finding) err() error { return &findingError{f: f, msg: f.message()} }

// findingError is an error that knows its finding.
type findingError struct {
	f   finding
	msg string
}

func (e *findingError) Error() string { return e.msg }

// addFunc collects a finding at a 1-based line and column.
type addFunc func(line, col int, sev Severity, f finding)

// num and list write values the raw way: a number in digits, a list as text
// with commas, so that Params stays flat.
func num(n int) string        { return strconv.Itoa(n) }
func list(xs []string) string { return strings.Join(xs, ", ") }
