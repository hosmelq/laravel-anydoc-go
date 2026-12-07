package anydoc_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	"github.com/hosmelq/laravel-anydoc-go"
)

// upload sends the fixture named fixtureName as an upload named name, and
// runs convert on it inside the request.
func upload(t *testing.T, fixtureName, name string, convert func(r *web.Request, upload *web.Upload) error) {
	t.Helper()

	sendUpload(t, uploadApp(t, convert), fixtureName, name)
}

// uploadApp returns an application whose POST /convert runs convert on the
// uploaded document.
func uploadApp(t *testing.T, convert func(r *web.Request, upload *web.Upload) error) *laraveltest.Client {
	t.Helper()

	return newApp(t, convertRoute(convert))
}

// sendUpload sends the fixture named fixtureName to client's POST /convert
// as an upload named name.
func sendUpload(t *testing.T, client *laraveltest.Client, fixtureName, name string) {
	t.Helper()

	client.Upload("/convert", nil, webtest.File{Content: read(t, fixtureName), Field: "document", Name: name}).AssertNoContent()

	if t.Failed() {
		t.FailNow()
	}
}

func TestConvertsAnUploadToMarkdown(t *testing.T) {
	t.Parallel()

	var markdown string

	upload(t, "docx-handmade-tables.docx", "report.docx", func(r *web.Request, upload *web.Upload) (err error) {
		markdown, err = anydoc.From(r).Upload(upload).Markdown(r)

		return err
	})

	if want := expected(t, "docx-handmade-tables.docx"); markdown != want {
		t.Fatalf("got Markdown\n%s\nwant\n%s", markdown, want)
	}
}

func TestConvertsAnUploadToADocument(t *testing.T) {
	t.Parallel()

	var doc *anydoc.Document

	upload(t, "docx-handmade-tables.docx", "report.docx", func(r *web.Request, upload *web.Upload) (err error) {
		doc, err = anydoc.From(r).Upload(upload).Document(r)

		return err
	})

	if len(doc.Blocks) != 2 {
		t.Fatalf("got %d blocks, want the table and the paragraph after it", len(doc.Blocks))
	}
}

func TestFallsBackToTheUploadNamesExtension(t *testing.T) {
	t.Parallel()

	var markdown string

	upload(t, "csv-sheet.csv", "sheet.csv", func(r *web.Request, upload *web.Upload) (err error) {
		markdown, err = anydoc.From(r).Upload(upload).Markdown(r)

		return err
	})

	if want := expected(t, "csv-sheet.csv"); markdown != want {
		t.Fatalf("got Markdown\n%s\nwant\n%s", markdown, want)
	}
}
