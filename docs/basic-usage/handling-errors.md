---
title: "Handling Errors"
description: "Tell why a conversion failed, and how each error answers when a handler returns it."
weight: 3
---

Each of the package's conversion errors carries its HTTP status, so a handler that fails with it through `web.Fail(err)` answers with that status.

## Conversion errors

A document that anydoc cannot convert fails with an error that answers `422 Unprocessable Content`. It wraps `*anydoc.ConvertError`, which `errors.As` still finds, and `errors.Is` matches it against a sentinel for its `Code`:

| Sentinel | Code | When |
| --- | --- | --- |
| `anydoc.ErrEncrypted` | `encrypted` | The document is encrypted or password-protected |
| `anydoc.ErrIO` | `io` | anydoc could not read part of the input |
| `anydoc.ErrMalformed` | `malformed` | The document is structurally unusable. `Detail` says what was wrong and `Part` names the part when known |
| `anydoc.ErrMissingPart` | `missingPart` | A required part is missing. `Part` names it |
| `anydoc.ErrNeedsOCR` | `needsOcr` | A PDF has scanned pages. `Pages` lists them, 1-indexed, and `PageCount` counts the document's pages |
| `anydoc.ErrResourceLimit` | `resourceLimit` | The document crossed one of anydoc's safety limits, such as a zip bomb or deep nesting. `Limit` names it and `Detail` says by how much |
| `anydoc.ErrUnsupported` | `unsupported` | The format is unknown or cannot be converted. `Detail` says why |

A later anydoc may add codes. A conversion error with a new code is still a `*anydoc.ConvertError`, matches no sentinel, and still answers `422`.

## Documents over the size limit

When [`ANYDOC_MAX_FILE_SIZE`](../configuration#size-limit) is set, a larger document fails with `*anydoc.TooLargeError` before it is converted, and answers `413 Content Too Large`. Its `Limit` is the limit in bytes:

```go
var tooLarge *anydoc.TooLargeError

if errors.As(err, &tooLarge) {
	return web.Abortf(http.StatusRequestEntityTooLarge, "Documents can be up to %d bytes.", tooLarge.Limit)
}
```

## OCR errors

When Firecrawl fails to OCR a scanned PDF sent with `.OCR()`, the conversion fails with an error that answers `502 Bad Gateway`. It wraps `*anydoc.OCRError`, which `errors.As` still finds. [OCR](../advanced-usage/ocr#errors) lists the causes.

## Handling an error

Match the errors you handle, and fail with the rest:

```go
func Import(r *web.Request) *web.Response {
	markdown, err := anydoc.From(r).File("storage/app/contract.pdf").Markdown(r)

	var convertErr *anydoc.ConvertError

	switch {
	case errors.Is(err, anydoc.ErrNeedsOCR) && errors.As(err, &convertErr):
		return web.Abortf(http.StatusUnprocessableEntity, "Pages %v of %d are scanned.", convertErr.Pages, convertErr.PageCount)
	case errors.Is(err, anydoc.ErrEncrypted):
		return web.Abortf(http.StatusUnprocessableEntity, "The contract is encrypted.")
	case err != nil:
		return web.Fail(err)
	}

	return web.Text(markdown)
}
```

## Other errors

Other errors pass through unchanged and answer `500 Internal Server Error`:

- Errors reading a file, locally or from a disk, so `errors.Is(err, fs.ErrNotExist)` works for a missing file, and `errors.Is(err, storage.ErrTooLarge)` for a file on a disk over 8 MiB when `ANYDOC_MAX_FILE_SIZE` is not set.
- `anydoc.ErrAborted`, which means anydoc stopped mid-conversion: a bug inside anydoc or a document too large for memory. The process keeps running, and the next conversion runs normally.
- The context's error, when it is canceled or passes its deadline.
