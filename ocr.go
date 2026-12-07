package anydoc

import (
	"context"
	"io"
	"net/http"

	"go.laravel.com/httpclient"
)

// OCR is a document whose scanned pages Firecrawl reads. Reach it with
// [Input.OCR].
type OCR struct {
	input *Input
}

// OCR sends the document to Firecrawl when it's a PDF whose pages need OCR.
// The document still converts locally first, so other documents send
// nothing. Firecrawl failures return an [*OCRError]. Only Markdown takes OCR.
func (i *Input) OCR() *OCR {
	return &OCR{input: i}
}

// Markdown converts the document to GitHub-Flavored Markdown, with
// Firecrawl's Markdown for a scanned PDF.
func (o *OCR) Markdown(ctx context.Context) (string, error) {
	return o.input.markdown(ctx, true)
}

// firecrawlTransport sends the core library's Firecrawl requests through the
// application's HTTP client, so tests fake them with httpclienttest. It turns
// off the client's 30-second timeout, which would cut OCR short: the core
// library bounds each request with FirecrawlTimeout on its context.
type firecrawlTransport struct{}

func (firecrawlTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	body, err := io.ReadAll(req.Body)
	_ = req.Body.Close()

	if err != nil {
		return nil, err
	}

	headers := make(map[string]string, len(req.Header))
	for name := range req.Header {
		headers[name] = req.Header.Get(name)
	}

	return httpclient.Headers(headers).
		Body(body, req.Header.Get("Content-Type")).
		Timeout(0).
		Stream(req.Context(), req.Method, req.URL.String())
}
