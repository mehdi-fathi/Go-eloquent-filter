package eloquentfilter

import "go.laravel.com/config"

// Config is the package's settings. Env-backed fields keep the PHP names.
// Other fields keep the PHP defaults and can be changed with New.
type Config struct {
	// Enabled turns filtering on. EloquentFilter_ENABLED sets it, and it is on unless set.
	Enabled bool
	// EnabledCustomDetection turns custom detections on.
	// EloquentFilter_Custom_Detection_ENABLED sets it, and it is on unless set.
	EnabledCustomDetection bool
	// RequestFilterKey nests filter values under one query key. Empty means every query key is a filter.
	RequestFilterKey string
	// IgnoreRequest lists query keys that filtering skips by default.
	IgnoreRequest []string
	// MaxLimit caps the special limit value. PHP default is 20.
	MaxLimit int
	// Namespace is the PHP class namespace used by the make-filter command.
	Namespace string
	// Log controls query logging.
	Log LogConfig
	// FilteringKeys holds named filter presets that an app may define.
	FilteringKeys map[string]any
	// RequestSalt is used when encoding and decoding hashed filters.
	RequestSalt int
	// CastMethodSign is the method prefix that changes a value before filtering.
	CastMethodSign string
	// CustomMethodSign is the method prefix for custom model filters.
	CustomMethodSign string
	// RateLimit controls filter request rate limiting.
	RateLimit RateLimitConfig
	// Cache holds rate-limit cache settings from the PHP config file.
	Cache CacheConfig
	// FuzzySearch holds character variations for fuzzy matching.
	FuzzySearch FuzzySearchConfig
	// Explain controls filter()->explain() output.
	Explain ExplainConfig
}

// LogConfig is the PHP log group.
type LogConfig struct {
	HasKeepingQuery bool
	MaxTimeQuery    *float64
	Type            string
}

// RateLimitConfig is the PHP rate_limit group.
type RateLimitConfig struct {
	// Enabled turns rate limiting on. EloquentFilter_RATE_LIMIT_ENABLED sets it, and it is off unless set.
	Enabled bool
	// MaxAttempts is EloquentFilter_RATE_LIMIT, default 60.
	MaxAttempts int
	// DecayMinutes is EloquentFilter_RATE_DECAY, default 1.
	DecayMinutes int
	// IncludeHeaders is EloquentFilter_RATE_LIMIT_HEADERS, default true.
	IncludeHeaders bool
	// ErrorMessage is EloquentFilter_RATE_LIMIT_MESSAGE.
	ErrorMessage string
}

// CacheConfig is the PHP cache group.
type CacheConfig struct {
	Prefix string
	// Store is EloquentFilter_CACHE_DRIVER. Empty means unset, matching PHP null.
	Store string
}

// FuzzySearchConfig is the PHP fuzzy_search group.
type FuzzySearchConfig struct {
	CharacterVariations map[string][]string
}

// ExplainConfig is the PHP explain group.
type ExplainConfig struct {
	// Enabled is EloquentFilter_EXPLAIN_ENABLED, and it is on unless set.
	Enabled bool
}

func readConfig(env *config.Env) Config {
	return Config{
		Enabled:                env.Bool("EloquentFilter_ENABLED", true),
		EnabledCustomDetection: env.Bool("EloquentFilter_Custom_Detection_ENABLED", true),
		RequestFilterKey:       "",
		IgnoreRequest:          []string{},
		MaxLimit:               20,
		Namespace:              `App\ModelFilters\`,
		Log: LogConfig{
			HasKeepingQuery: false,
			MaxTimeQuery:    nil,
			Type:            "eloquentFilter.query",
		},
		FilteringKeys:    map[string]any{},
		RequestSalt:      1234,
		CastMethodSign:   "filterSet",
		CustomMethodSign: "filterCustom",
		RateLimit: RateLimitConfig{
			Enabled:        env.Bool("EloquentFilter_RATE_LIMIT_ENABLED", false),
			MaxAttempts:    env.Int("EloquentFilter_RATE_LIMIT", 60),
			DecayMinutes:   env.Int("EloquentFilter_RATE_DECAY", 1),
			IncludeHeaders: env.Bool("EloquentFilter_RATE_LIMIT_HEADERS", true),
			ErrorMessage:   env.String("EloquentFilter_RATE_LIMIT_MESSAGE", "Too many filter requests. Please try again later."),
		},
		Cache: CacheConfig{
			Prefix: "eloquent_filter_rate_limit:",
			Store:  env.String("EloquentFilter_CACHE_DRIVER", ""),
		},
		FuzzySearch: FuzzySearchConfig{
			CharacterVariations: defaultFuzzyVariations(),
		},
		Explain: ExplainConfig{
			Enabled: env.Bool("EloquentFilter_EXPLAIN_ENABLED", true),
		},
	}
}

func defaultFuzzyVariations() map[string][]string {
	return map[string][]string{
		"a": {"a", "@", "4"},
		"e": {"e", "3"},
		"i": {"i", "1", "!"},
		"o": {"o", "0"},
		"s": {"s", "5", "$"},
		"t": {"t", "7"},
		"g": {"g", "9"},
		"l": {"l", "1"},
		"z": {"z", "2"},
		"b": {"b", "8"},
	}
}
