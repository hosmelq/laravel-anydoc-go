---
title: "Introduction"
description: "Laravel Anydoc Go converts Word, PowerPoint, Excel, OpenDocument, RTF, EPUB, CSV, and PDF files to Markdown from Laravel Go."
weight: 1
---

Laravel Anydoc Go converts Word, PowerPoint, Excel, OpenDocument, RTF, EPUB, CSV, and PDF files to GitHub-Flavored Markdown, or to [anydoc](https://github.com/firecrawl/anydoc)'s document model, from [Laravel Go](https://laravel.com/go). It runs anydoc with [anydoc for Go](https://hosmelq.com/docs/anydoc-go/v0.1/introduction/), so your application needs only Go: no cgo, no system libraries, and no binaries to install.

## Quick start

After [installing the package](installation), convert a file in a handler:

```go
package reports

import (
	"github.com/hosmelq/laravel-anydoc-go"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	markdown, err := anydoc.From(r).File("storage/app/report.docx").Markdown(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(markdown)
}
```

## Supported formats

| Format | Extensions |
| --- | --- |
| CSV | `.csv` |
| EPUB | `.epub` |
| Excel | `.xls`, `.xlsb`, `.xlsm`, `.xlsx` |
| OpenDocument | `.odp`, `.ods`, `.odt` |
| PDF | `.pdf` |
| PowerPoint | `.pot`, `.pps`, `.ppsm`, `.ppsx`, `.ppt`, `.pptm`, `.pptx` |
| Rich Text Format | `.rtf` |
| Word | `.doc`, `.docm`, `.docx` |

## Next steps

- [Converting documents](basic-usage/converting-documents) covers local files, uploads, bytes, storage disks, and formats.
- [Document model](basic-usage/document-model) converts documents to anydoc's model instead of Markdown.
- [Handling errors](basic-usage/handling-errors) explains why a conversion fails and how to respond.
- [Testing](basic-usage/testing) fakes conversions in application tests.
- [How it works](advanced-usage/how-it-works) explains how the package compiles and caches anydoc.
- [OCR](advanced-usage/ocr) sends scanned PDFs to Firecrawl.
- [Configuration](configuration) lists the package's settings.
