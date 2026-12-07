---
title: "Configuration"
description: "Set where the package caches the compiled anydoc module, limit the size of the documents it converts, set the Firecrawl API key, URL, and timeout, and override settings in code."
weight: 3
---

The package reads its settings from environment variables, as Laravel reads its own:

| Variable | Field | Default | Description |
| --- | --- | --- | --- |
| `ANYDOC_CACHE_DIR` | `CacheDir` | `storage/framework/cache/anydoc` under the base path | The directory that caches the compiled anydoc module. See [How it works](advanced-usage/how-it-works#caching-the-compiled-module). |
| `ANYDOC_FIRECRAWL_API_KEY` | `FirecrawlAPIKey` | None | The Firecrawl API key. Firecrawl also accepts requests without one, at lower limits. |
| `ANYDOC_FIRECRAWL_API_URL` | `FirecrawlAPIURL` | `https://api.firecrawl.dev` | The Firecrawl API's base URL. |
| `ANYDOC_FIRECRAWL_TIMEOUT` | `FirecrawlTimeout` | 300 seconds | How long one request to Firecrawl may take. The variable takes whole seconds, and the field is a `time.Duration`. |
| `ANYDOC_MAX_FILE_SIZE` | `MaxFileSize` | `0`, no limit | The largest document to convert, in bytes. See [Size limit](#size-limit). |

The Firecrawl settings apply to [OCR](advanced-usage/ocr). anydoc for Go's own `FIRECRAWL_API_KEY` and `FIRECRAWL_API_URL` do not apply.

A value that does not parse stops the application at startup, listed with Laravel's own invalid settings.

## Size limit

Set `ANYDOC_MAX_FILE_SIZE` to reject documents larger than that many bytes, from every source, before they are converted:

```dotenv
ANYDOC_MAX_FILE_SIZE=20971520
```

Local files and uploads are checked by their size before they are read, bytes by their length, and files on a disk are read up to the limit with the disk's `GetWithLimit`, which replaces the disk's 8 MiB limit. A larger document fails with `*anydoc.TooLargeError`, which answers `413 Content Too Large`. See [Handling errors](basic-usage/handling-errors#documents-over-the-size-limit).

Without it, the package sets no limit of its own: files on a disk keep the 8 MiB limit of the disk's `Get`, uploads keep the route's upload limit, 16 MiB by default, and local files and bytes have none.

## Overriding settings in code

The variables fill the fields of `anydoc.Config`. To set a field in code instead, pass a function to `anydoc.New` in `bootstrap/app.go`. It runs after the package reads the environment, and every other field keeps its value from the environment:

```go
Packages: []laravel.Package{
	anydoc.New(func(cfg *anydoc.Config) {
		cfg.CacheDir = "/var/cache/anydoc"
	}),
},
```
