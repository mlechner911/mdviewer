// Package de holds the German sentences of the checker's findings.
//
// mlcext reports a finding with a stable Code, the values of its sentence
// (Params) and an English Message. Programs with German readers, such as
// MarkSafe and the MLC Sensor Monitor, take the sentence from here, so that
// all of them show the same wording.
package de

import (
	"strings"

	"github.com/mlechner911/mdviewer/mlcext"
)

// Text is the German sentence of a finding. A code this package does not
// know (a host that runs a newer mlcext rule set than its texts) keeps the
// English Message.
func Text(d mlcext.Diagnostic) string { return text(d.Code, d.Params, d.Message) }

// FieldErrorText is the German sentence of a field error of ExtractFields.
func FieldErrorText(e mlcext.FieldError) string { return text(e.Code, e.Params, e.Message) }

// Diagnostics returns ds with German messages; ds itself stays as it is.
func Diagnostics(ds []mlcext.Diagnostic) []mlcext.Diagnostic {
	out := make([]mlcext.Diagnostic, len(ds))
	for i, d := range ds {
		d.Message = Text(d)
		out[i] = d
	}
	return out
}

// Message is the German sentence of a code and variant with "{param}" for
// its values, as mlcext.CodeInfo.Message is the English one; false when
// there is none.
func Message(code, variant string) (string, bool) {
	s, ok := sentences[code+"/"+variant]
	return s, ok
}

func text(code string, params map[string]string, fallback string) string {
	variant := params["variant"]
	tpl, ok := Message(code, variant)
	if !ok {
		return fallback
	}
	pairs := make([]string, 0, 2*len(params))
	for name, value := range params {
		if name != "variant" {
			pairs = append(pairs, "{"+name+"}", shown(code, variant, name, value))
		}
	}
	return strings.NewReplacer(pairs...).Replace(tpl)
}

var kinds = map[string]string{
	"check": "ein Ankreuzfeld", "text": "ein Textfeld", "multiline": "ein mehrzeiliges Textfeld", "signature": "ein Unterschriftsfeld",
}

// shown is a value as the German sentence shows it, where that is not the
// raw value.
func shown(code, variant, name, value string) string {
	switch {
	case code == "field-duplicate-conflict" && variant == "kind" && name != "field" && name != "first_line":
		if s, ok := kinds[value]; ok {
			return s
		}
	case code == "field-duplicate-conflict" && variant == "pattern" && name != "field" && name != "first_line":
		if value == "" {
			return "keins"
		}
		return "`" + value + "`"
	case code == "pdf-field-glyph-missing" && name == "chars":
		return strings.Join(strings.Split(value, ", "), "“, „")
	}
	return value
}
