---
title: "Converting Documents"
description: "Convert local files, uploads, bytes, and files on storage disks to Markdown or to anydoc's document model, and name or detect their format."
weight: 1
---

`anydoc.From(ctx)` returns the package's converter. Pick the document's source, [name its format](#formats) if needed, then call `.Markdown(ctx)` for Markdown or `.Document(ctx)` for [anydoc's document model](document-model).

Each call takes a context that carries the application. In a handler, pass the request; jobs and commands pass the `ctx` they receive.

## Local files

`File(path)` converts a file on the local disk. A relative path resolves against the application's base path, and an absolute path is used as it is:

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

Conversion runs on the calling goroutine, so a handler converts on the goroutine that serves its request.

## Uploads

`Upload(upload)` converts a `*web.Upload` from the request. The field is `nil` when the request sends no file, so [validate](https://laravel.com/go/docs/validation#files) it as required first:

```go
package reports

import (
	"github.com/hosmelq/laravel-anydoc-go"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type StoreReport struct {
	Document *web.Upload `json:"document"`
}

func (f *StoreReport) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Document, rule.Required))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreReport]()
	if err != nil {
		return web.Fail(err)
	}

	markdown, err := anydoc.From(r).Upload(form.Document).Markdown(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(markdown)
}
```

Laravel deletes each upload once the response has been sent, so convert it inside the request, not from a job or a goroutine that outlives the handler. To convert it later, [store the upload](https://laravel.com/go/docs/requests#keeping-uploaded-files) first and convert the stored file.

## Bytes

`Bytes(data)` converts a document you already hold in memory, such as one your application downloaded:

```go
markdown, err := anydoc.From(ctx).Bytes(data).Markdown(ctx)
```

Bytes have no file name, so their format comes from the content alone, and CSV needs [its format named](#formats).

## Storage disks

`Disk(name)` reads a file from one of the application's [storage disks](https://laravel.com/go/docs/filesystem), such as `s3`, and `DefaultDisk()` from the default disk, which `FILESYSTEM_DISK` names. The path is relative to the disk's root:

```go
markdown, err := anydoc.From(r).Disk("s3").File("reports/report.docx").Markdown(r)

markdown, err = anydoc.From(r).DefaultDisk().File("report.docx").Markdown(r)
```

`Disk` panics when `config.Filesystems.Disks` defines no disk with that name, as `storage.From(ctx).Disk(name)` does. The file is read into memory with the disk's `Get`, so a file larger than 8 MiB fails with `storage.ErrTooLarge`, unless [`ANYDOC_MAX_FILE_SIZE`](../configuration#size-limit) sets another limit.

## Formats

Without a format, the package detects it from the content, then from the extension of the path, on the local disk or a storage disk, or of the upload's name. Most formats carry a signature, so a `.docx` file with the wrong extension still converts. CSV has no signature, so CSV bytes, or a CSV file or upload without the `.csv` extension, need their format named with `.Format()`:

```go
markdown, err := anydoc.From(r).File("storage/app/export.txt").Format(anydoc.CSV).Markdown(r)
```

The formats are `anydoc.CSV`, `anydoc.DOC`, `anydoc.DOCX`, `anydoc.EPUB`, `anydoc.ODP`, `anydoc.ODS`, `anydoc.ODT`, `anydoc.PDF`, `anydoc.PPT`, `anydoc.PPTX`, `anydoc.RTF`, and `anydoc.XLSX`, which stands for every Excel workbook.

To detect a format yourself, call `anydoc.From(r).FormatFromBytes(r, data)`, `anydoc.FormatFromExtension(extension)`, or `anydoc.FormatFromPath(path)`.
