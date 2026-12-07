package anydoc

import (
	"errors"
	"strconv"
	"time"

	"go.laravel.com/config"
)

// Config is the package's settings. Register reads them from the
// environment, then applies the functions passed to [New].
type Config struct {
	// CacheDir is where the compiled anydoc module is cached, so a restart
	// compiles it in tens of milliseconds instead of seconds.
	// ANYDOC_CACHE_DIR sets it, and it defaults to the storage path's
	// framework/cache/anydoc.
	CacheDir string
	// FirecrawlAPIKey is sent to Firecrawl as a bearer token when set.
	// ANYDOC_FIRECRAWL_API_KEY sets it.
	FirecrawlAPIKey string
	// FirecrawlAPIURL is Firecrawl's base URL. ANYDOC_FIRECRAWL_API_URL sets
	// it, and it defaults to https://api.firecrawl.dev.
	FirecrawlAPIURL string
	// FirecrawlTimeout bounds each request to Firecrawl.
	// ANYDOC_FIRECRAWL_TIMEOUT sets it in whole seconds, and it defaults to
	// 300 seconds.
	FirecrawlTimeout time.Duration
	// MaxFileSize is the largest document to convert, in bytes, or 0 for no
	// limit. ANYDOC_MAX_FILE_SIZE sets it.
	MaxFileSize int64

	// fake replaces the conversions when [Fake.Install] installs it.
	fake *Fake
}

// readConfig reads the settings from env, with app's storage path for the
// default cache directory.
func readConfig(env *config.Env, app config.App) Config {
	return Config{
		CacheDir:         env.String("ANYDOC_CACHE_DIR", app.StoragePath("framework", "cache", "anydoc")),
		FirecrawlAPIKey:  env.String("ANYDOC_FIRECRAWL_API_KEY", ""),
		FirecrawlAPIURL:  env.String("ANYDOC_FIRECRAWL_API_URL", "https://api.firecrawl.dev"),
		FirecrawlTimeout: time.Duration(env.Value("ANYDOC_FIRECRAWL_TIMEOUT", 300, parseCount)) * time.Second,
		MaxFileSize:      env.Value("ANYDOC_MAX_FILE_SIZE", 0, parseCount),
	}
}

// parseCount parses a whole number from 0.
func parseCount(value string) (int64, error) {
	n, err := strconv.ParseUint(value, 10, 63)
	if err != nil {
		return 0, errors.New("isn't a whole number from 0")
	}

	return int64(n), nil
}
