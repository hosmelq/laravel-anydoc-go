---
title: "OCR"
description: "Send scanned PDFs to Firecrawl for OCR, handle its failures, and fake it in tests."
weight: 2
---

A scanned PDF, or one with image-only pages that have no text for anydoc to extract, fails with `anydoc.ErrNeedsOCR`. Call `.OCR()` before `.Markdown(ctx)` to send such a PDF to [Firecrawl Parse](https://docs.firecrawl.dev) and get its Markdown back:

```go
markdown, err := anydoc.From(r).Disk("s3").File("scans/scan.pdf").OCR().Markdown(r)
```

The document still converts locally first, so `.OCR()` costs nothing for documents that do not need it. Only a PDF that fails with `ErrNeedsOCR` goes to Firecrawl, whole, pages with text included. Without `.OCR()`, it fails with `ErrNeedsOCR` and nothing is sent.

OCR produces Markdown only, so `.OCR()` returns a type whose only method is `Markdown`, and asking for OCR with `Document` does not compile. Call `.Format()` before `.OCR()`.

## Firecrawl requests

The request goes to `{ANYDOC_FIRECRAWL_API_URL}/v2/parse`, with `ANYDOC_FIRECRAWL_API_KEY` as a bearer token when it is set. Firecrawl also accepts requests without a key, at lower limits. See [Configuration](../configuration). The PDF is sent under the upload's name, or the base name of the local or disk path, and as `document.pdf` for bytes.

The request goes through [Laravel's HTTP client](https://laravel.com/go/docs/http-client), so your client settings and hooks apply to it, with `ANYDOC_FIRECRAWL_TIMEOUT` in place of the client's 30-second timeout, because OCR often takes longer. It runs in the context you pass to `Markdown`, so it stops when the request or the job ends.

## Errors

When Firecrawl fails, the conversion fails with an error that answers `502 Bad Gateway` when a handler returns it. It wraps `*anydoc.OCRError`, which `errors.As` still finds. Its `Kind` says why, `Status` holds the response's status (0 when no response arrived), and `Message` holds Firecrawl's error, or `HTTP {status}` when the response has none. For `OCRConnectionFailed`, `Message` holds the client's error instead:

| Kind | When |
| --- | --- |
| `anydoc.OCRConnectionFailed` | The request got no complete response, for example because the connection failed or `ANYDOC_FIRECRAWL_TIMEOUT` passed. `Err` holds the client's error |
| `anydoc.OCRInvalidAPIKey` | Firecrawl rejected the API key, with `401` |
| `anydoc.OCRMissingMarkdown` | Firecrawl responded without Markdown, or with a body that is not the expected JSON |
| `anydoc.OCROutOfCredits` | The Firecrawl account is out of credits, with `402` |
| `anydoc.OCRRateLimited` | Firecrawl limited the request rate, with `429` |
| `anydoc.OCRRejected` | Firecrawl responded with success but did not parse the document |
| `anydoc.OCRRequestFailed` | Firecrawl responded with another status |

Use `errors.As` to handle one of these cases:

```go
func Scan(r *web.Request) *web.Response {
	markdown, err := anydoc.From(r).File("storage/app/scan.pdf").OCR().Markdown(r)

	var ocrErr *anydoc.OCRError

	switch {
	case errors.As(err, &ocrErr) && ocrErr.Kind == anydoc.OCROutOfCredits:
		return web.Abortf(http.StatusServiceUnavailable, "OCR is unavailable right now.")
	case err != nil:
		return web.Fail(err)
	}

	return web.Text(markdown)
}
```

## Testing

To skip the conversion altogether, install a [fake](../basic-usage/testing#faking-conversions) and assert its `OCR` field. To run it, fake Firecrawl with [`httpclienttest`](https://laravel.com/go/docs/http-client#testing), since the request goes through Laravel's HTTP client:

```go
func TestScansTheContract(t *testing.T) {
	client := tests.New(t)
	firecrawl := httpclienttest.New(client).Respond("api.firecrawl.dev/*", httpclienttest.JSON(map[string]any{
		"data":    map[string]string{"markdown": "# Contract"},
		"success": true,
	}))

	client.Get("/scan").AssertOK().AssertSee("# Contract")

	firecrawl.AssertSent(func(req *httpclienttest.Request) bool { return req.HasFile("file", "scan.pdf") })
}
```
