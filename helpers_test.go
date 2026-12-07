package anydoc_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	core "github.com/hosmelq/anydoc-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/hosmelq/laravel-anydoc-go"
)

// cacheDir is the compilation cache the tests share, so each application
// compiles anydoc's module from it instead of from scratch.
var cacheDir string

// TestMain fills the shared cache once, before the tests that run in
// parallel would each compile the module.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "laravel-anydoc-go-test-")
	if err == nil {
		err = core.New(core.Config{CacheDir: dir}).Precompile(context.Background())
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	cacheDir = dir
	code := m.Run()
	_ = os.RemoveAll(dir)

	os.Exit(code)
}

func newApp(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{"ANYDOC_CACHE_DIR": cacheDir}),
	}, with...)

	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{anydoc.New()},
	}, with...)
}

// fixture returns the absolute path of the fixture named name.
func fixture(t testing.TB, name string) string {
	t.Helper()

	path, err := filepath.Abs(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}

	return path
}

// expected returns the Markdown anydoc produces for the fixture named name.
func expected(t testing.TB, name string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", name+".md"))
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

// read returns the content of the fixture named name.
func read(t testing.TB, name string) []byte {
	t.Helper()

	data, err := os.ReadFile(fixture(t, name))
	if err != nil {
		t.Fatal(err)
	}

	return data
}

// convertRoute adds a POST /convert that runs convert on the uploaded
// document, and answers 204 unless binding or convert fails.
func convertRoute(convert func(r *web.Request, upload *web.Upload) error) laraveltest.Option {
	return laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Routes.Bare = func(route *routing.Router, _ *config.Config) {
			route.Post("/convert", func(r *web.Request) *web.Response {
				form, err := r.Bind[struct {
					Document *web.Upload `json:"document"`
				}]()
				if err == nil {
					err = convert(r, form.Document)
				}

				if err != nil {
					return web.Fail(err)
				}

				return web.NoContent()
			})
		}
	})
}
