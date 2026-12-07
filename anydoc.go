// Package anydoc converts Word, PowerPoint, Excel, OpenDocument, RTF, EPUB,
// CSV, and PDF documents to GitHub-Flavored Markdown, or to anydoc's document
// model, in Laravel applications.
package anydoc

import (
	"context"
	"net/http"
	"os"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/web"

	"github.com/hosmelq/anydoc-go"
)

// Package is the package that applications list in laravel.Options.Packages.
// Make it with [New].
type Package struct {
	configure []func(cfg *Config)
}

// New returns the package. Each configure function changes the settings that
// the package read from the environment.
func New(configure ...func(cfg *Config)) *Package {
	return &Package{configure: configure}
}

// Register installs a new [Converter] in an application, so applications
// built from the same package don't share one.
func (p *Package) Register(app *laravel.Registrar) error {
	cfg := readConfig(app.Env(), app.Config().App)
	for _, change := range p.configure {
		change(&cfg)
	}

	app.Services(&Converter{
		basePath: app.Config().App.BasePath,
		converter: anydoc.New(anydoc.Config{
			CacheDir:         cfg.CacheDir,
			FirecrawlAPIKey:  cfg.FirecrawlAPIKey,
			FirecrawlAPIURL:  cfg.FirecrawlAPIURL,
			FirecrawlTimeout: cfg.FirecrawlTimeout,
			HTTPClient:       &http.Client{Transport: firecrawlTransport{}},
		}),
		fake:        cfg.fake,
		filesystems: app.Config().Filesystems,
		maxFileSize: cfg.MaxFileSize,
	})

	return nil
}

// Converter converts documents. Reach the one an application installed with
// [From].
type Converter struct {
	basePath    string
	converter   *anydoc.Converter
	fake        *Fake
	filesystems config.Filesystems
	maxFileSize int64
}

// From returns the Converter that ctx's application installed. It panics
// when the application didn't install the package.
func From(ctx context.Context) *Converter {
	return laravel.ServicesOf[*Converter](ctx)
}

// FormatFromBytes detects the format from data's content. It reports false
// for content without a signature, such as CSV, and always with a [Fake]
// installed, which detects nothing.
func (c *Converter) FormatFromBytes(ctx context.Context, data []byte) (Format, bool, error) {
	if c.fake != nil {
		return "", false, nil
	}

	return c.converter.FormatFromBytes(ctx, data)
}

// File converts the local file at path. A relative path resolves against the
// application's base path.
func (c *Converter) File(path string) *Input {
	resolved := path
	if !filepath.IsAbs(path) {
		resolved = filepath.Join(c.basePath, path)
	}

	return &Input{converter: c, name: filepath.Base(path), read: func(context.Context) ([]byte, error) { return c.readFile(resolved) }, source: Source{Path: path}}
}

// Upload converts an uploaded file. The framework deletes uploads after the
// response, so convert them inside the request.
func (c *Converter) Upload(upload *web.Upload) *Input {
	return &Input{converter: c, name: upload.Name, read: func(context.Context) ([]byte, error) { return c.readFile(upload.Path()) }, size: upload.Size, source: Source{Upload: upload.Name}}
}

// Bytes converts data. CSV has no signature, so it needs [Input.Format].
func (c *Converter) Bytes(data []byte) *Input {
	return &Input{converter: c, read: func(context.Context) ([]byte, error) { return data, c.checkSize(int64(len(data))) }, size: int64(len(data)), source: Source{Bytes: len(data)}}
}

// readFile reads the local file at path, after checking its size against
// the limit.
func (c *Converter) readFile(path string) ([]byte, error) {
	if c.maxFileSize > 0 {
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}

		if err := c.checkSize(info.Size()); err != nil {
			return nil, err
		}
	}

	return os.ReadFile(path)
}

// checkSize fails with a [TooLargeError] when size exceeds the limit.
func (c *Converter) checkSize(size int64) error {
	if c.maxFileSize > 0 && size > c.maxFileSize {
		return &TooLargeError{Limit: c.maxFileSize}
	}

	return nil
}

// Input is a document to convert. Without [Input.Format], the format is
// detected from the content, then from the extension of its path or upload
// name.
type Input struct {
	converter *Converter
	format    Format
	// name is the file name: the path's base name or the upload's name, and
	// empty for bytes.
	name string
	read func(ctx context.Context) ([]byte, error)
	// size is the document's size when it's known without reading it, for
	// bytes and uploads, so the fake checks it against the limit.
	size   int64
	source Source
}

// Format names the document's format instead of detecting it.
func (i *Input) Format(format Format) *Input {
	i.format = format

	return i
}

// Markdown converts the document to GitHub-Flavored Markdown.
func (i *Input) Markdown(ctx context.Context) (string, error) {
	return i.markdown(ctx, false)
}

// markdown converts the document to GitHub-Flavored Markdown, sending it to
// Firecrawl when ocr is set and it needs OCR.
func (i *Input) markdown(ctx context.Context, ocr bool) (string, error) {
	if fake := i.converter.fake; fake != nil {
		return fake.markdown(i, ocr)
	}

	data, format, err := i.load(ctx)
	if err != nil {
		return "", withStatus(err)
	}

	opts := []anydoc.MarkdownOption{anydoc.WithFormat(format), anydoc.WithFileName(i.name)}
	if ocr {
		opts = append(opts, anydoc.WithOCR())
	}

	markdown, err := i.converter.converter.Markdown(ctx, data, opts...)

	return markdown, withStatus(err)
}

// Document converts the document to anydoc's document model. PDFs have no
// document model, so they fail with [ErrUnsupported].
func (i *Input) Document(ctx context.Context) (*Document, error) {
	if fake := i.converter.fake; fake != nil {
		return fake.document(i)
	}

	data, format, err := i.load(ctx)
	if err != nil {
		return nil, withStatus(err)
	}

	doc, err := i.converter.converter.ToDocument(ctx, data, anydoc.WithFormat(format))

	return doc, withStatus(err)
}

// load reads the document and returns it with its format: the one
// [Input.Format] named, else the one its content carries, else the one its
// name's extension names. Without a known extension, detection is left to
// the conversion, which reports content without a signature as unsupported.
func (i *Input) load(ctx context.Context) ([]byte, Format, error) {
	data, err := i.read(ctx)
	if err != nil || i.format != "" {
		return data, i.format, err
	}

	fallback, ok := anydoc.FormatFromPath(i.name)
	if !ok {
		return data, "", nil
	}

	format, ok, err := i.converter.converter.FormatFromBytes(ctx, data)
	if err != nil || ok {
		return data, format, err
	}

	return data, fallback, nil
}
