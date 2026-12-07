package anydoc_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/hosmelq/laravel-anydoc-go"
)

func TestConvertsAFileOnADiskToMarkdown(t *testing.T) {
	t.Parallel()

	client := newApp(t, laraveltest.FakeDisk("public"))
	put(t, client, "public", "reports/report.docx", "docx-handmade-tables.docx")

	markdown, err := anydoc.From(client.Context()).Disk("public").File("reports/report.docx").Markdown(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if want := expected(t, "docx-handmade-tables.docx"); markdown != want {
		t.Fatalf("got Markdown\n%s\nwant\n%s", markdown, want)
	}
}

func TestConvertsAFileOnADiskToADocument(t *testing.T) {
	t.Parallel()

	client := newApp(t, laraveltest.FakeDisk("public"))
	put(t, client, "public", "reports/report.docx", "docx-handmade-tables.docx")

	doc, err := anydoc.From(client.Context()).Disk("public").File("reports/report.docx").Document(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(doc.Blocks) != 2 {
		t.Fatalf("got %d blocks, want the table and the paragraph after it", len(doc.Blocks))
	}

	if _, ok := doc.Blocks[0].(anydoc.Table); !ok {
		t.Fatalf("got %#v, want a table", doc.Blocks[0])
	}
}

func TestFallsBackToTheDiskPathsExtension(t *testing.T) {
	t.Parallel()

	client := newApp(t, laraveltest.FakeDisk("public"))
	put(t, client, "public", "exports/sheet.csv", "csv-sheet.csv")

	markdown, err := anydoc.From(client.Context()).Disk("public").File("exports/sheet.csv").Markdown(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if want := expected(t, "csv-sheet.csv"); markdown != want {
		t.Fatalf("got Markdown\n%s\nwant\n%s", markdown, want)
	}
}

func TestConvertsAFileOnTheDefaultDisk(t *testing.T) {
	t.Parallel()

	client := newApp(t, laraveltest.Env(map[string]string{"FILESYSTEM_DISK": "public"}), laraveltest.FakeDisk())
	put(t, client, "public", "report.docx", "docx-handmade-tables.docx")

	markdown, err := anydoc.From(client.Context()).DefaultDisk().File("report.docx").Markdown(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if want := expected(t, "docx-handmade-tables.docx"); markdown != want {
		t.Fatalf("got Markdown\n%s\nwant\n%s", markdown, want)
	}
}

func TestDiskPanicsForAnUndefinedDisk(t *testing.T) {
	t.Parallel()

	client := newApp(t)

	defer func() {
		if recover() == nil {
			t.Fatal("Disk returned a disk missing from the filesystems config")
		}
	}()

	anydoc.From(client.Context()).Disk("missing")
}

// put stores the fixture named name at path on the disk named disk.
func put(t testing.TB, client *laraveltest.Client, disk, path, name string) {
	t.Helper()

	if err := client.Disk(disk).Put(client.Context(), path, read(t, name)); err != nil {
		t.Fatal(err)
	}
}
