package anydoc_test

import (
	"errors"
	"net/http"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/storage"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	"github.com/hosmelq/laravel-anydoc-go"
)

// assertTooLarge fails t unless err is a TooLargeError for limit.
func assertTooLarge(t *testing.T, err error, limit int64) {
	t.Helper()

	var tooLarge *anydoc.TooLargeError
	if !errors.As(err, &tooLarge) || tooLarge.Limit != limit {
		t.Fatalf("got %v, want a TooLargeError with a limit of %d", err, limit)
	}
}

func TestBytesOverTheLimitFail(t *testing.T) {
	t.Parallel()

	client := newApp(t, laraveltest.Env(map[string]string{"ANYDOC_MAX_FILE_SIZE": "100"}))

	_, err := anydoc.From(client.Context()).Bytes(make([]byte, 101)).Markdown(client.Context())

	assertTooLarge(t, err, 100)
}

func TestLocalFilesOverTheLimitFail(t *testing.T) {
	t.Parallel()

	client := newApp(t, laraveltest.Env(map[string]string{"ANYDOC_MAX_FILE_SIZE": "1000"}))

	_, err := anydoc.From(client.Context()).File(fixture(t, "docx-handmade-tables.docx")).Markdown(client.Context())

	assertTooLarge(t, err, 1000)
}

func TestUploadsOverTheLimitAnswer413(t *testing.T) {
	t.Parallel()

	client := newApp(t,
		laraveltest.Env(map[string]string{"ANYDOC_MAX_FILE_SIZE": "1000"}),
		convertRoute(func(r *web.Request, upload *web.Upload) error {
			_, err := anydoc.From(r).Upload(upload).Markdown(r)

			return err
		}),
	)

	client.Upload("/convert", nil, webtest.File{Content: read(t, "docx-handmade-tables.docx"), Field: "document", Name: "report.docx"}).
		AssertStatus(http.StatusRequestEntityTooLarge)
}

func TestFilesOnADiskOverTheLimitFail(t *testing.T) {
	t.Parallel()

	client := newApp(t, laraveltest.Env(map[string]string{"ANYDOC_MAX_FILE_SIZE": "1000"}), laraveltest.FakeDisk("public"))
	put(t, client, "public", "report.docx", "docx-handmade-tables.docx")

	_, err := anydoc.From(client.Context()).Disk("public").File("report.docx").Markdown(client.Context())

	assertTooLarge(t, err, 1000)
}

func TestTheLimitLiftsTheDisksDefaultLimit(t *testing.T) {
	t.Parallel()

	large := make([]byte, storage.MaxGet+1)

	unlimited := newApp(t, laraveltest.FakeDisk("public"))
	if err := unlimited.Disk("public").Put(unlimited.Context(), "large.docx", large); err != nil {
		t.Fatal(err)
	}

	if _, err := anydoc.From(unlimited.Context()).Disk("public").File("large.docx").Markdown(unlimited.Context()); !errors.Is(err, storage.ErrTooLarge) {
		t.Fatalf("got %v without a limit, want the disk's own limit", err)
	}

	limited := newApp(t, laraveltest.Env(map[string]string{"ANYDOC_MAX_FILE_SIZE": "16777216"}), laraveltest.FakeDisk("public"))
	if err := limited.Disk("public").Put(limited.Context(), "large.docx", large); err != nil {
		t.Fatal(err)
	}

	if _, err := anydoc.From(limited.Context()).Disk("public").File("large.docx").Markdown(limited.Context()); !errors.Is(err, anydoc.ErrMalformed) {
		t.Fatalf("got %v with a limit over 8 MiB, want the document read and converted", err)
	}
}
