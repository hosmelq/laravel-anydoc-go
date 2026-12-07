package anydoc_test

import (
	"errors"
	"io/fs"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/hosmelq/laravel-anydoc-go"
)

// newConvertingApp returns an application whose GET /convert/{name} converts
// the fixture named name to Markdown, failing with the conversion's error.
func newConvertingApp(t *testing.T) *laraveltest.Client {
	t.Helper()

	return newApp(t,
		laraveltest.Env(map[string]string{"APP_BASE_PATH": fixture(t, "")}),
		laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
			options.Routes.Bare = func(route *routing.Router, _ *config.Config) {
				route.Get("/convert/{name}", func(r *web.Request) *web.Response {
					markdown, err := anydoc.From(r).File(r.PathValue("name")).Markdown(r)
					if err != nil {
						return web.Fail(err)
					}

					return web.Text(markdown)
				})
			}
		}),
	)
}

func TestAConversionErrorAnswers422(t *testing.T) {
	t.Parallel()

	newConvertingApp(t).Get("/convert/malformed-truncated--errors.docx").AssertUnprocessable()
}

func TestAConversionErrorStillMatchesItsSentinelAndType(t *testing.T) {
	t.Parallel()

	client := newApp(t)

	_, err := anydoc.From(client.Context()).File(fixture(t, "malformed-truncated--errors.docx")).Document(client.Context())

	var convertErr *anydoc.ConvertError
	if !errors.Is(err, anydoc.ErrMalformed) || !errors.As(err, &convertErr) || convertErr.Code != "malformed" {
		t.Fatalf("got %v, want a malformed ConvertError", err)
	}
}

func TestOtherErrorsPassThroughAndAnswer500(t *testing.T) {
	t.Parallel()

	client := newConvertingApp(t)

	client.Get("/convert/missing.docx").AssertServerError()

	_, err := anydoc.From(client.Context()).File("missing.docx").Markdown(client.Context())
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("got %v, want a missing file", err)
	}
}
