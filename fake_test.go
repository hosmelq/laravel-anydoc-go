package anydoc_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	"github.com/hosmelq/laravel-anydoc-go"
)

// fakeApp returns an application that converts with fake.
func fakeApp(t testing.TB, fake *anydoc.Fake, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	return laraveltest.New(t, laravel.Options{Packages: []laravel.Package{anydoc.New(fake.Install)}}, with...)
}

func TestTheFakeRecordsMarkdownAndReturnsItsMarkdown(t *testing.T) {
	t.Parallel()

	fake := anydoc.NewFake(t).WithMarkdown("# Report")
	client := fakeApp(t, fake)

	markdown, err := anydoc.From(client.Context()).File("missing/report.docx").Markdown(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if markdown != "# Report" {
		t.Fatalf("got Markdown %q, want the fake's", markdown)
	}

	want := []anydoc.Conversion{{Output: anydoc.OutputMarkdown, Source: anydoc.Source{Path: "missing/report.docx"}}}
	if got := fake.Converted(); len(got) != 1 || got[0] != want[0] {
		t.Fatalf("got conversions %+v, want %+v", got, want)
	}
}

// recorder records the failures a fake reports instead of failing the test.
type recorder struct {
	testing.TB

	mu       sync.Mutex
	failures []string
}

func (r *recorder) Errorf(format string, args ...any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.failures = append(r.failures, fmt.Sprintf(format, args...))
}

// failed returns the failures recorded.
func (r *recorder) failed() string {
	r.mu.Lock()
	defer r.mu.Unlock()

	return strings.Join(r.failures, "\n")
}

func TestTheFakeReturnsItsDocument(t *testing.T) {
	t.Parallel()

	want := &anydoc.Document{Blocks: []anydoc.Block{&anydoc.Paragraph{}}}
	fake := anydoc.NewFake(t).WithDocumentFunc(func(c anydoc.Conversion) *anydoc.Document {
		if c.Source.Bytes != 3 || c.Output != anydoc.OutputDocument {
			t.Errorf("got conversion %+v, want the bytes' document", c)
		}

		return want
	})
	client := fakeApp(t, fake)

	doc, err := anydoc.From(client.Context()).Bytes([]byte("abc")).Document(client.Context())
	if err != nil || doc != want {
		t.Fatalf("got %v, %v, want the fake's document", doc, err)
	}
}

func TestTheFakeRecordsAndFailsADocumentWithoutADocumentResponse(t *testing.T) {
	t.Parallel()

	rec := &recorder{TB: t}
	fake := anydoc.NewFake(rec)
	client := fakeApp(t, fake)

	_, err := anydoc.From(client.Context()).File("slides.pptx").Document(client.Context())
	if err == nil {
		t.Fatal("got no error, want the missing document response")
	}

	if failed := rec.failed(); !strings.Contains(failed, "Document") || !strings.Contains(failed, "WithDocument") {
		t.Fatalf("got failure %q, want it to name Document and WithDocument", failed)
	}

	want := []anydoc.Conversion{{Output: anydoc.OutputDocument, Source: anydoc.Source{Path: "slides.pptx"}}}
	if got := fake.Converted(); !slices.Equal(got, want) {
		t.Fatalf("got conversions %+v, want %+v", got, want)
	}
}

func TestTheFakeRecordsEachSource(t *testing.T) {
	t.Parallel()

	fake := anydoc.NewFake(t).WithMarkdownFunc(func(c anydoc.Conversion) string { return "# " + c.Source.Upload })

	var markdown string

	client := fakeApp(t, fake, convertRoute(func(r *web.Request, upload *web.Upload) (err error) {
		markdown, err = anydoc.From(r).Upload(upload).Markdown(r)

		return err
	}))

	client.Upload("/convert", nil, webtest.File{Content: []byte("name"), Field: "document", Name: "report.docx"}).AssertNoContent()

	if markdown != "# report.docx" {
		t.Fatalf("got Markdown %q, want the one built from the upload's name", markdown)
	}

	if _, err := anydoc.From(client.Context()).Disk("public").File("scans/scan.pdf").Format(anydoc.PDF).OCR().Markdown(client.Context()); err != nil {
		t.Fatal(err)
	}

	want := []anydoc.Conversion{
		{Output: anydoc.OutputMarkdown, Source: anydoc.Source{Upload: "report.docx"}},
		{Format: anydoc.PDF, OCR: true, Output: anydoc.OutputMarkdown, Source: anydoc.Source{Disk: "public", Path: "scans/scan.pdf"}},
	}
	if got := fake.Converted(); !slices.Equal(got, want) {
		t.Fatalf("got conversions %+v, want %+v", got, want)
	}
}

func TestTheFakeStillPanicsForAnUndefinedDisk(t *testing.T) {
	t.Parallel()

	client := fakeApp(t, anydoc.NewFake(t))

	defer func() {
		if recover() == nil {
			t.Fatal("Disk didn't panic for an undefined disk")
		}
	}()

	anydoc.From(client.Context()).Disk("s3")
}

func TestTheFakeStillLimitsBytesAndUploads(t *testing.T) {
	t.Parallel()

	rec := &recorder{TB: t}
	fake := anydoc.NewFake(rec)
	client := fakeApp(t, fake,
		laraveltest.Env(map[string]string{"ANYDOC_MAX_FILE_SIZE": "100"}),
		convertRoute(func(r *web.Request, upload *web.Upload) error {
			_, err := anydoc.From(r).Upload(upload).Markdown(r)

			return err
		}),
	)

	client.Upload("/convert", nil, webtest.File{Content: make([]byte, 101), Field: "document", Name: "report.docx"}).
		AssertStatus(http.StatusRequestEntityTooLarge)

	_, err := anydoc.From(client.Context()).Bytes(make([]byte, 101)).Markdown(client.Context())
	assertTooLarge(t, err, 100)

	_, err = anydoc.From(client.Context()).Bytes(make([]byte, 101)).Document(client.Context())
	assertTooLarge(t, err, 100)

	if failed := rec.failed(); failed != "" {
		t.Fatalf("got failure %q, want the too-large Document to fail without one", failed)
	}

	want := []anydoc.Conversion{
		{Output: anydoc.OutputMarkdown, Source: anydoc.Source{Upload: "report.docx"}},
		{Output: anydoc.OutputMarkdown, Source: anydoc.Source{Bytes: 101}},
		{Output: anydoc.OutputDocument, Source: anydoc.Source{Bytes: 101}},
	}
	if got := fake.Converted(); !slices.Equal(got, want) {
		t.Fatalf("got conversions %+v, want %+v", got, want)
	}
}

func TestTheFakeDetectsNoFormat(t *testing.T) {
	t.Parallel()

	client := fakeApp(t, anydoc.NewFake(t))

	format, ok, err := anydoc.From(client.Context()).FormatFromBytes(client.Context(), read(t, "docx-handmade-tables.docx"))
	if format != "" || ok || err != nil {
		t.Fatalf("got %q, %v, %v, want no format", format, ok, err)
	}
}

func TestTheFakesAssertionsReportThroughItsT(t *testing.T) {
	t.Parallel()

	isCSV := func(c anydoc.Conversion) bool { return c.Format == anydoc.CSV }
	isDOCX := func(c anydoc.Conversion) bool { return c.Format == anydoc.DOCX }

	tests := []struct {
		assert func(fake *anydoc.Fake)
		fails  bool
		name   string
	}{
		{name: "AssertConverted a match", assert: func(fake *anydoc.Fake) { fake.AssertConverted(isCSV) }},
		{name: "AssertConverted no match", assert: func(fake *anydoc.Fake) { fake.AssertConverted(isDOCX) }, fails: true},
		{name: "AssertConvertedCount the count", assert: func(fake *anydoc.Fake) { fake.AssertConvertedCount(1) }},
		{name: "AssertConvertedCount another count", assert: func(fake *anydoc.Fake) { fake.AssertConvertedCount(2) }, fails: true},
		{name: "AssertNotConverted no match", assert: func(fake *anydoc.Fake) { fake.AssertNotConverted(isDOCX) }},
		{name: "AssertNotConverted a match", assert: func(fake *anydoc.Fake) { fake.AssertNotConverted(isCSV) }, fails: true},
		{name: "AssertNothingConverted a conversion", assert: func(fake *anydoc.Fake) { fake.AssertNothingConverted() }, fails: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			rec := &recorder{TB: t}
			fake := anydoc.NewFake(rec)
			client := fakeApp(t, fake)

			if _, err := anydoc.From(client.Context()).Bytes([]byte("a,b")).Format(anydoc.CSV).Markdown(client.Context()); err != nil {
				t.Fatal(err)
			}

			test.assert(fake)

			if failed := rec.failed(); (failed != "") != test.fails {
				t.Fatalf("got failure %q, want a failure: %t", failed, test.fails)
			}
		})
	}
}
