package anydoc_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"github.com/hosmelq/laravel-anydoc-go"
)

// settings returns the settings the package reads from env, after configure.
func settings(t *testing.T, env map[string]string, configure ...func(cfg *anydoc.Config)) anydoc.Config {
	t.Helper()

	var got anydoc.Config

	configure = append(configure, func(cfg *anydoc.Config) { got = *cfg })
	laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{anydoc.New(configure...)},
	}, laraveltest.Env(env))

	return got
}

func TestTheSettingsHaveDefaults(t *testing.T) {
	t.Parallel()

	got := settings(t, map[string]string{"APP_BASE_PATH": "/srv/app"})

	want := anydoc.Config{
		CacheDir:         "/srv/app/storage/framework/cache/anydoc",
		FirecrawlAPIURL:  "https://api.firecrawl.dev",
		FirecrawlTimeout: 300 * time.Second,
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestTheEnvironmentSetsEverySetting(t *testing.T) {
	t.Parallel()

	got := settings(t, map[string]string{
		"ANYDOC_CACHE_DIR":         "/tmp/anydoc",
		"ANYDOC_FIRECRAWL_API_KEY": "fc-key",
		"ANYDOC_FIRECRAWL_API_URL": "https://firecrawl.example.com",
		"ANYDOC_FIRECRAWL_TIMEOUT": "45",
		"ANYDOC_MAX_FILE_SIZE":     "1048576",
	})

	want := anydoc.Config{
		CacheDir:         "/tmp/anydoc",
		FirecrawlAPIKey:  "fc-key",
		FirecrawlAPIURL:  "https://firecrawl.example.com",
		FirecrawlTimeout: 45 * time.Second,
		MaxFileSize:      1048576,
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestCallbacksChangeTheSettingsInOrder(t *testing.T) {
	t.Parallel()

	got := settings(t,
		map[string]string{"ANYDOC_FIRECRAWL_API_KEY": "fc-key", "ANYDOC_MAX_FILE_SIZE": "1024"},
		func(cfg *anydoc.Config) { cfg.MaxFileSize = 2048 },
		func(cfg *anydoc.Config) { cfg.MaxFileSize *= 2 },
	)

	if got.MaxFileSize != 4096 || got.FirecrawlAPIKey != "fc-key" {
		t.Fatalf("got %+v, want MaxFileSize 4096 and the key from the environment", got)
	}
}

func TestApplicationsBuiltFromOnePackageKeepTheirOwnSettings(t *testing.T) {
	t.Parallel()

	options := laravel.Options{Packages: []laravel.Package{anydoc.New()}}
	strict := laraveltest.New(t, options, laraveltest.Env(map[string]string{"ANYDOC_CACHE_DIR": cacheDir, "ANYDOC_MAX_FILE_SIZE": "1"}))
	laraveltest.New(t, options, laraveltest.Env(map[string]string{"ANYDOC_CACHE_DIR": cacheDir, "ANYDOC_MAX_FILE_SIZE": "5"}))

	var tooLarge *anydoc.TooLargeError

	_, err := anydoc.From(strict.Context()).Bytes([]byte("a,b")).Format(anydoc.CSV).Markdown(strict.Context())
	if !errors.As(err, &tooLarge) || tooLarge.Limit != 1 {
		t.Fatalf("got %v, want the first application's limit of 1 byte", err)
	}
}

func TestAnUnparseableValueStopsTheApplication(t *testing.T) {
	t.Parallel()

	_, err := laravel.New(laravel.Options{
		Config: laraveltest.Config(),
		Env: config.NewEnv(map[string]string{
			"ANYDOC_FIRECRAWL_TIMEOUT": "soon",
			"ANYDOC_MAX_FILE_SIZE":     "-1",
		}),
		Packages: []laravel.Package{anydoc.New()},
	})

	if err == nil || !strings.Contains(err.Error(), "ANYDOC_FIRECRAWL_TIMEOUT") || !strings.Contains(err.Error(), "ANYDOC_MAX_FILE_SIZE") {
		t.Fatalf("got %v, want errors for both variables", err)
	}
}

func TestCompilesIntoTheStoragePathsCacheByDefault(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{anydoc.New()}},
		laraveltest.Env(map[string]string{"APP_BASE_PATH": base}))

	if _, err := anydoc.From(client.Context()).File(fixture(t, "csv-sheet.csv")).Markdown(client.Context()); err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(filepath.Join(base, "storage", "framework", "cache", "anydoc"))
	if err != nil || len(entries) == 0 {
		t.Fatalf("got %d cache entries (%v), want the compiled module", len(entries), err)
	}
}
