---
title: "Testing"
description: "Install a fake converter in application tests, assert which conversions ran, and run real conversions against faked disks and Firecrawl."
weight: 4
---

Install a fake in your application tests to skip conversions and assert which ones ran. To test real conversions, fake the storage disk or the HTTP client instead.

## Faking conversions

`anydoc.NewFake(t)` returns a fake that reads no file, converts nothing, sends no request to Firecrawl, and does not compile anydoc. It records each `Markdown` call instead, with or without `.OCR()`, and each `Document` call. Install it by passing its `Install` method to `anydoc.New`.

Your tests build the application from `bootstrap.Options()`, which already lists the package, and an application lists each package once. Add an option that replaces the package it lists with one that installs the fake, and keep the fake for your assertions:

```go
// fakeAnydoc replaces the anydoc package with one that installs fake.
func fakeAnydoc(fake *anydoc.Fake) laraveltest.Option {
	return laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		for i, pkg := range options.Packages {
			if _, ok := pkg.(*anydoc.Package); ok {
				options.Packages[i] = anydoc.New(fake.Install)
			}
		}
	})
}

func TestConvertsTheUploadedReport(t *testing.T) {
	fake := anydoc.NewFake(t).WithMarkdown("# Report")
	client := tests.New(t, fakeAnydoc(fake))

	client.Upload("/reports", nil, webtest.FakeFile("document", "report.docx", 100)).AssertOK().AssertSee("# Report")

	fake.AssertConverted(func(c anydoc.Conversion) bool { return c.Source.Upload == "report.docx" })
}
```

Your handlers keep calling `anydoc.From(r)` and the same methods; only the test changes. `Install` runs after the package reads the environment, so the fake replaces only the conversions.

## Responses

The fake's `Markdown` returns `""` unless you set its Markdown with `WithMarkdown`, or with `WithMarkdownFunc`, which builds it from the `Conversion`:

```go
fake := anydoc.NewFake(t).WithMarkdownFunc(func(c anydoc.Conversion) string {
	if c.Source.Upload != "" {
		return "# " + c.Source.Upload
	}

	return "# Document"
})
```

`Document` returns the document you set with `WithDocument`, or with `WithDocumentFunc`, which builds it from the `Conversion`. Without one, `Document` records the call, fails the test, and returns an error:

```go
fake := anydoc.NewFake(t).WithDocument(&anydoc.Document{})
```

`FormatFromBytes` detects nothing with the fake installed, and reports no format.

## Validation

The fake keeps the checks that need no I/O, so the same input fails in your tests as in production:

- `ANYDOC_MAX_FILE_SIZE` still applies to bytes and uploads, so a larger one is recorded, then fails with `*anydoc.TooLargeError`. The fake reads no local or disk file, so it cannot check their size.
- `Disk(name)` and `DefaultDisk()` still panic when the filesystems configuration does not define the disk. The fake does not build the disk, so an S3 disk needs no bucket or credentials in tests.

## Assertions

Each recorded `anydoc.Conversion` has these fields:

| Field | Holds |
| --- | --- |
| `Format` | The format passed to `.Format()`, or empty. The fake detects nothing. |
| `OCR` | Whether the conversion was started with `.OCR()`. |
| `Output` | `anydoc.OutputMarkdown` or `anydoc.OutputDocument`. |
| `Source` | An `anydoc.Source` with `Path` as given to `File`, `Upload` with the upload's name, `Bytes` with their length, or `Disk` with the disk's name and `Path` with the path on it. |

The assertions follow the names of Laravel's fakes, and report their failures to the `t` you passed to `NewFake`:

```go
func TestImportsTheCSV(t *testing.T) {
	fake := anydoc.NewFake(t)
	client := tests.New(t, fakeAnydoc(fake))

	client.Post("/imports", nil).AssertRedirect("/imports")

	fake.AssertConvertedCount(1)
	fake.AssertConverted(func(c anydoc.Conversion) bool { return c.Format == anydoc.CSV })
	fake.AssertNotConverted(func(c anydoc.Conversion) bool { return c.Output == anydoc.OutputDocument })

	if source := fake.Converted()[0].Source; source != (anydoc.Source{Disk: "s3", Path: "imports/users.csv"}) {
		t.Errorf("converted %+v", source)
	}
}
```

| Method | Asserts |
| --- | --- |
| `AssertConverted(match)` | A recorded conversion satisfies `match`. |
| `AssertConvertedCount(count)` | The fake recorded exactly `count` conversions. |
| `AssertNotConverted(match)` | No recorded conversion satisfies `match`. |
| `AssertNothingConverted()` | The fake recorded no conversions. |

`Converted()` returns the recorded conversions in order.

## Real conversions

To run the real conversion in a test, keep the package your application lists and fake what it reaches. For a [storage disk](converting-documents#storage-disks), fake the disk with `laraveltest.FakeDisk` and put the document on it:

```go
func TestConvertsTheReport(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	if err := client.Disk("public").Put(client.Context(), "report.csv", []byte("name,score\nAda,10\n")); err != nil {
		t.Fatal(err)
	}

	markdown, err := anydoc.From(client.Context()).Disk("public").File("report.csv").Markdown(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(markdown, "| Ada | 10 |") {
		t.Errorf("got Markdown %q", markdown)
	}
}
```

[OCR](../advanced-usage/ocr#testing) sends its request through Laravel's HTTP client, so fake Firecrawl with `httpclienttest`.
