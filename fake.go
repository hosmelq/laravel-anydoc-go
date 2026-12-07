package anydoc

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
)

// Fake replaces the package's conversions in an application's tests. It
// reads no file, converts nothing, and sends no request: it records each
// conversion and returns the response you set. Make one with [NewFake] and
// install it with [Fake.Install]:
//
//	fake := anydoc.NewFake(t).WithMarkdown("# Report")
//	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{anydoc.New(fake.Install)}})
type Fake struct {
	t testing.TB

	documentFunc func(Conversion) *Document
	markdownFunc func(Conversion) string

	mu        sync.Mutex
	converted []Conversion
}

// Conversion is a conversion that a [Fake] recorded.
type Conversion struct {
	// Format is the format passed to [Input.Format], or empty. The fake
	// detects nothing.
	Format Format
	// OCR reports whether the conversion asked for [Input.OCR].
	OCR bool
	// Output is what the conversion returned: Markdown or a document.
	Output Output
	// Source is the document converted.
	Source Source
}

// Source is the document a [Conversion] converted. Only the fields of its
// kind are set.
type Source struct {
	// Bytes is the length of the bytes passed to [Converter.Bytes].
	Bytes int
	// Disk is the name of the disk that holds the file at Path.
	Disk string
	// Path is the path passed to [Converter.File], as given, or the path on
	// Disk.
	Path string
	// Upload is the name of the upload passed to [Converter.Upload].
	Upload string
}

// Output is what a [Conversion] returned.
type Output string

// The outputs of a [Conversion].
const (
	OutputDocument Output = "document"
	OutputMarkdown Output = "markdown"
)

// NewFake returns a fake whose assertions report to t. Its Markdown is "",
// and it has no document until [Fake.WithDocument] sets one.
func NewFake(t testing.TB) *Fake {
	return &Fake{markdownFunc: func(Conversion) string { return "" }, t: t}
}

// Install installs f in place of the package's conversions. Pass it to
// [New].
func (f *Fake) Install(cfg *Config) {
	cfg.fake = f
}

// WithDocument makes Document return doc, and returns f.
func (f *Fake) WithDocument(doc *Document) *Fake {
	return f.WithDocumentFunc(func(Conversion) *Document { return doc })
}

// WithDocumentFunc makes Document return what doc returns for the
// conversion, and returns f.
func (f *Fake) WithDocumentFunc(doc func(Conversion) *Document) *Fake {
	f.documentFunc = doc

	return f
}

// WithMarkdown makes Markdown return markdown, and returns f.
func (f *Fake) WithMarkdown(markdown string) *Fake {
	return f.WithMarkdownFunc(func(Conversion) string { return markdown })
}

// WithMarkdownFunc makes Markdown return what markdown returns for the
// conversion, and returns f.
func (f *Fake) WithMarkdownFunc(markdown func(Conversion) string) *Fake {
	f.markdownFunc = markdown

	return f
}

// Converted returns the recorded conversions, in order.
func (f *Fake) Converted() []Conversion {
	f.mu.Lock()
	defer f.mu.Unlock()

	return slices.Clone(f.converted)
}

// AssertConverted fails the test unless a recorded conversion satisfies
// match:
//
//	fake.AssertConverted(func(c anydoc.Conversion) bool {
//		return c.Source.Upload == "report.docx" && c.OCR
//	})
func (f *Fake) AssertConverted(match func(c Conversion) bool) {
	f.t.Helper()

	if converted := f.Converted(); !slices.ContainsFunc(converted, match) {
		f.t.Errorf("anydoc: expected a matching conversion, but there was none. Converted:\n%s", describe(converted))
	}
}

// AssertConvertedCount fails the test unless f recorded count conversions.
func (f *Fake) AssertConvertedCount(count int) {
	f.t.Helper()

	if converted := f.Converted(); len(converted) != count {
		f.t.Errorf("anydoc: expected %d conversions, but there were %d. Converted:\n%s", count, len(converted), describe(converted))
	}
}

// AssertNotConverted fails the test if a recorded conversion satisfies
// match.
func (f *Fake) AssertNotConverted(match func(c Conversion) bool) {
	f.t.Helper()

	if converted := f.Converted(); slices.ContainsFunc(converted, match) {
		f.t.Errorf("anydoc: expected no matching conversion, but there was one. Converted:\n%s", describe(converted))
	}
}

// AssertNothingConverted fails the test if f recorded a conversion.
func (f *Fake) AssertNothingConverted() {
	f.t.Helper()

	if converted := f.Converted(); len(converted) > 0 {
		f.t.Errorf("anydoc: expected no conversions, but there were %d. Converted:\n%s", len(converted), describe(converted))
	}
}

// describe lists converted, one conversion per line.
func describe(converted []Conversion) string {
	if len(converted) == 0 {
		return "  (nothing)"
	}

	lines := make([]string, len(converted))
	for i, c := range converted {
		lines[i] = fmt.Sprintf("  %+v", c)
	}

	return strings.Join(lines, "\n")
}

// markdown records input's conversion to Markdown and returns the fake's
// Markdown.
func (f *Fake) markdown(input *Input, ocr bool) (string, error) {
	conversion, err := f.record(input, OutputMarkdown, ocr)
	if err != nil {
		return "", err
	}

	return f.markdownFunc(conversion), nil
}

// document records input's conversion to a document and returns the fake's
// document. Without one, it fails the test.
func (f *Fake) document(input *Input) (*Document, error) {
	conversion, err := f.record(input, OutputDocument, false)
	if err != nil {
		return nil, err
	}

	if f.documentFunc == nil {
		f.t.Helper()
		f.t.Errorf("anydoc: Document was called on a fake without a document: set one with WithDocument or WithDocumentFunc")

		return nil, errors.New("anydoc: the fake has no document")
	}

	return f.documentFunc(conversion), nil
}

// record records input's conversion to output. Then, like the real
// conversion, it fails with a [TooLargeError] for bytes and uploads over the
// limit.
func (f *Fake) record(input *Input, output Output, ocr bool) (Conversion, error) {
	conversion := Conversion{Format: input.format, OCR: ocr, Output: output, Source: input.source}

	f.mu.Lock()
	f.converted = append(f.converted, conversion)
	f.mu.Unlock()

	return conversion, input.converter.checkSize(input.size)
}
