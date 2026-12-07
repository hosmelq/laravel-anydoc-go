package anydoc_test

import (
	"errors"
	"net/http"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/hosmelq/laravel-anydoc-go"
)

const scanned = "pdf-handmade-scanned.pdf"

// firecrawlEnv points the package at a Firecrawl with a key.
var firecrawlEnv = laraveltest.Env(map[string]string{
	"ANYDOC_FIRECRAWL_API_KEY": "fc-key",
	"ANYDOC_FIRECRAWL_API_URL": "https://firecrawl.example.com",
})

func TestOCRSendsAScannedPDFToFirecrawl(t *testing.T) {
	t.Parallel()

	client := newApp(t, firecrawlEnv)
	firecrawl := httpclienttest.New(client).
		Respond("firecrawl.example.com/*", httpclienttest.JSON(map[string]any{
			"data":    map[string]string{"markdown": "# Scanned"},
			"success": true,
		})).
		PreventStrayRequests()

	markdown, err := anydoc.From(client.Context()).File(fixture(t, scanned)).OCR().Markdown(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if markdown != "# Scanned\n" {
		t.Fatalf("got Markdown %q, want Firecrawl's", markdown)
	}

	firecrawl.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPost &&
			req.URL == "https://firecrawl.example.com/v2/parse" &&
			req.HasHeader("Authorization", "Bearer fc-key") &&
			req.HasFile("file", scanned)
	})
}

func TestOCRSendsAnUploadUnderItsName(t *testing.T) {
	t.Parallel()

	client := uploadApp(t, func(r *web.Request, upload *web.Upload) error {
		_, err := anydoc.From(r).Upload(upload).OCR().Markdown(r)

		return err
	})
	firecrawl := httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]any{
		"data":    map[string]string{"markdown": "# Contract"},
		"success": true,
	}))

	sendUpload(t, client, scanned, "contract.pdf")

	firecrawl.AssertSent(func(req *httpclienttest.Request) bool { return req.HasFile("file", "contract.pdf") })
}

func TestAnOCRFailureAnswers502(t *testing.T) {
	t.Parallel()

	var err error

	client := newApp(t, firecrawlEnv, laraveltest.Env(map[string]string{"APP_BASE_PATH": fixture(t, "")}),
		laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
			options.Routes.Bare = func(route *routing.Router, _ *config.Config) {
				route.Get("/ocr", func(r *web.Request) *web.Response {
					_, err = anydoc.From(r).File(scanned).OCR().Markdown(r)

					return web.Fail(err)
				})
			}
		}),
	)
	httpclienttest.New(client).Respond("firecrawl.example.com/*", httpclienttest.JSON(map[string]string{"error": "Payment required"}).WithStatus(http.StatusPaymentRequired))

	client.Get("/ocr").AssertStatus(http.StatusBadGateway)

	ocrErr, ok := errors.AsType[*anydoc.OCRError](err)
	if !ok || ocrErr.Kind != anydoc.OCROutOfCredits {
		t.Fatalf("got %v, want an out-of-credits OCRError", err)
	}
}

func TestWithoutOCRAScannedPDFSendsNothing(t *testing.T) {
	t.Parallel()

	client := newApp(t, firecrawlEnv)
	firecrawl := httpclienttest.New(client)

	_, err := anydoc.From(client.Context()).File(fixture(t, scanned)).Markdown(client.Context())
	if !errors.Is(err, anydoc.ErrNeedsOCR) {
		t.Fatalf("got %v, want ErrNeedsOCR", err)
	}

	firecrawl.AssertNothingSent()
}
