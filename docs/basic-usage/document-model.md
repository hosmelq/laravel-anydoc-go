---
title: "Document Model"
description: "Convert documents to anydoc's document model of blocks, inlines, tables, notes, and assets."
weight: 2
---

Markdown is one rendering of a document. anydoc first parses each document into a model of typed blocks and inlines, and `.Document(ctx)` returns that model, for code that needs the structure: headings with their levels, table cells with their spans, or the bytes of embedded images.

## Converting

`.Document(ctx)` takes the same sources and formats as `.Markdown(ctx)`, and returns a `*anydoc.Document`:

```go
doc, err := anydoc.From(r).File("storage/app/slides.pptx").Document(r)
```

PDFs convert to Markdown directly and have no document model, so they fail with `anydoc.ErrUnsupported`.

## Walking a document

A `Document` holds the body in `Blocks`, the footnotes and endnotes in `Notes`, and the embedded files, such as images, in `Assets`. Walk the body with a type switch:

```go
for _, block := range doc.Blocks {
	switch block := block.(type) {
	case anydoc.Heading:
		fmt.Println("heading", block.Level)
	case anydoc.Table:
		fmt.Println("table with", len(block.Grid), "rows")
	}
}
```

The package declares every type and constant of the model, such as `anydoc.Heading`, `anydoc.Table`, and `anydoc.MarkerDecimal`, as aliases of anydoc for Go's, so the model works the same in both. Its [document model guide](https://hosmelq.com/docs/anydoc-go/v0.1/basic-usage/document-model/) describes each type and its fields.
