---
title: "Installation"
description: "Install Laravel Anydoc Go with go get and list it in your application's packages."
weight: 2
---

Add the module and list the package in your application. The package needs no configuration to convert documents.

## Requirements

Laravel Anydoc Go requires Laravel Go 0.3 and Go 1.27 or later. It builds with `CGO_ENABLED=0` on every platform Go supports.

## Install the package

Add the module with `go get`:

```bash
go get github.com/hosmelq/laravel-anydoc-go
```

Then list the package in `Packages` in `bootstrap/app.go`:

```go
package bootstrap

import (
	"github.com/hosmelq/laravel-anydoc-go"
	laravel "go.laravel.com"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{anydoc.New()},
		// ...
	}
}
```

The module's package is named `anydoc`. Handlers, jobs, and commands reach it with `anydoc.From(ctx)`, which panics when the application does not list the package.

The package declares the formats, the document model, and the errors of anydoc for Go under its own name, so your application imports only `github.com/hosmelq/laravel-anydoc-go`.

## Versioning

Releases stay at 0.x while Laravel Go is at 0.x. Until the framework reaches 1.0, its minor releases may break its API and its patch releases never do, so each Laravel Go minor gets a new minor of this package.

## Next steps

[Convert your first document](basic-usage/converting-documents), and see [Configuration](configuration) for the package's settings.
