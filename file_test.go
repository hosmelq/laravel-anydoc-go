package anydoc_test

import (
	"os"
	"path/filepath"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	"github.com/hosmelq/laravel-anydoc-go"
)

func TestConvertsALocalFileToMarkdown(t *testing.T) {
	t.Parallel()

	client := newApp(t)

	markdown, err := anydoc.From(client.Context()).File(fixture(t, "docx-handmade-tables.docx")).Markdown(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if want := expected(t, "docx-handmade-tables.docx"); markdown != want {
		t.Fatalf("got Markdown\n%s\nwant\n%s", markdown, want)
	}
}

func TestConvertsALocalFileToADocument(t *testing.T) {
	t.Parallel()

	client := newApp(t)

	doc, err := anydoc.From(client.Context()).File(fixture(t, "docx-handmade-tables.docx")).Document(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(doc.Blocks) != 2 {
		t.Fatalf("got %d blocks, want the table and the paragraph after it", len(doc.Blocks))
	}

	table, ok := doc.Blocks[0].(anydoc.Table)
	if !ok || table.HeaderRows != 1 || len(table.Grid) != 3 {
		t.Fatalf("got %#v, want a table with a header row and two more rows", doc.Blocks[0])
	}

	if _, ok := doc.Blocks[1].(anydoc.Paragraph); !ok {
		t.Fatalf("got %#v, want a paragraph", doc.Blocks[1])
	}
}

func TestResolvesARelativePathAgainstTheBasePath(t *testing.T) {
	t.Parallel()

	client := newApp(t, laraveltest.Env(map[string]string{"APP_BASE_PATH": fixture(t, "")}))

	markdown, err := anydoc.From(client.Context()).File("docx-handmade-tables.docx").Markdown(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if want := expected(t, "docx-handmade-tables.docx"); markdown != want {
		t.Fatalf("got Markdown\n%s\nwant\n%s", markdown, want)
	}
}

func TestFallsBackToThePathsExtension(t *testing.T) {
	t.Parallel()

	client := newApp(t)

	markdown, err := anydoc.From(client.Context()).File(fixture(t, "csv-sheet.csv")).Markdown(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if want := expected(t, "csv-sheet.csv"); markdown != want {
		t.Fatalf("got Markdown\n%s\nwant\n%s", markdown, want)
	}
}

func TestConvertsInTheFormatItNames(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "export.txt")
	if err := os.WriteFile(path, read(t, "csv-sheet.csv"), 0o600); err != nil {
		t.Fatal(err)
	}

	client := newApp(t)

	markdown, err := anydoc.From(client.Context()).File(path).Format(anydoc.CSV).Markdown(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if want := expected(t, "csv-sheet.csv"); markdown != want {
		t.Fatalf("got Markdown\n%s\nwant\n%s", markdown, want)
	}
}

func TestFromPanicsWithoutThePackage(t *testing.T) {
	t.Parallel()

	client := laraveltest.New(t, laravel.Options{})

	defer func() {
		if recover() == nil {
			t.Fatal("From returned without the package installed")
		}
	}()

	anydoc.From(client.Context())
}

func TestDetectsTheFormatFromBytes(t *testing.T) {
	t.Parallel()

	client := newApp(t)

	format, ok, err := anydoc.From(client.Context()).FormatFromBytes(client.Context(), read(t, "docx-handmade-tables.docx"))
	if err != nil || !ok || format != anydoc.DOCX {
		t.Fatalf("got %q, %v, %v, want DOCX", format, ok, err)
	}
}
