// Package mlcext checks Markdown documents written with the MLC Markdown
// Extension.
//
// The MLC Markdown Extension is NOT standard Markdown. It is a form extension
// for Markdown documents (SOPs, forms, reports) that the MLC PDF toolkit
// (mlcdoc / mlcmd2pdf) turns into fillable PDFs: form fields
// "[@…]", field tooltips "<!--* … -->", fill hints "<!--! … -->", document
// header lines ("**Dokumenten-ID:** SOP-QM-001") and the upload front
// matter. See docs/MLC-EXTENSIONS.md in the MarkSafe repository.
//
// The package is the single source of these rules for every MLC tool: the
// MarkSafe editor shows its diagnostics, and a host such as the MLC Sensor
// Monitor uses the same checks on upload. Form fields follow mlcmd2pdf (src/form.rs) exactly, so a
// document without errors here is one mlcdoc accepts.
//
// Messages are English, for logs, the command line and every program
// without texts of its own. The German sentences ship with the module
// (package locale/de), so that MarkSafe and the Sensor Monitor show the same
// wording. For other languages every diagnostic carries a stable Code and
// the values of its sentence (Params), and Codes lists what a host has to
// cover.
package mlcext
