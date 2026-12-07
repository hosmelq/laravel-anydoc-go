package anydoc_test

import (
	"testing"

	"github.com/hosmelq/laravel-anydoc-go"
)

func TestConvertsBytesToMarkdown(t *testing.T) {
	t.Parallel()

	client := newApp(t)

	markdown, err := anydoc.From(client.Context()).Bytes(read(t, "docx-handmade-tables.docx")).Markdown(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if want := expected(t, "docx-handmade-tables.docx"); markdown != want {
		t.Fatalf("got Markdown\n%s\nwant\n%s", markdown, want)
	}
}

func TestConvertsBytesToADocument(t *testing.T) {
	t.Parallel()

	client := newApp(t)

	doc, err := anydoc.From(client.Context()).Bytes(read(t, "docx-handmade-tables.docx")).Document(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(doc.Blocks) != 2 {
		t.Fatalf("got %d blocks, want the table and the paragraph after it", len(doc.Blocks))
	}
}

func TestConvertsCSVBytesInTheFormatItNames(t *testing.T) {
	t.Parallel()

	client := newApp(t)

	markdown, err := anydoc.From(client.Context()).Bytes(read(t, "csv-sheet.csv")).Format(anydoc.CSV).Markdown(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if want := expected(t, "csv-sheet.csv"); markdown != want {
		t.Fatalf("got Markdown\n%s\nwant\n%s", markdown, want)
	}
}
