---
title: "How It Works"
description: "How the package runs anydoc, and how it compiles and caches the anydoc module."
weight: 1
---

The package converts with [anydoc for Go](https://hosmelq.com/docs/anydoc-go/v0.1/introduction/), which embeds [anydoc](https://github.com/firecrawl/anydoc) compiled to WebAssembly and runs it with [wazero](https://wazero.io), a WebAssembly runtime written in Go. Your application builds with `CGO_ENABLED=0` and cross-compiles like any other Go program.

## Compiling the module

The package creates one converter when the application starts, and the converter compiles the module to native code on the first conversion. Every later conversion reuses the compiled code, and the converter is safe for concurrent use, so handlers, jobs, and commands share it.

## Caching the compiled module

A cold compile takes about 2.5 seconds. The package caches the compiled module in `storage/framework/cache/anydoc` under the application's base path, so after a restart the first conversion loads it in about 50 milliseconds. The cache takes about 21 MB.

To cache it elsewhere, such as a directory that survives deploys, set `ANYDOC_CACHE_DIR`:

```dotenv
ANYDOC_CACHE_DIR=/var/cache/anydoc
```
