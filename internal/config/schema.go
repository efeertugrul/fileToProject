package config

type Config struct {
	ListenAddr         string
	Workspace          string
	APIKeys            []string
	MaxChunkSize       int64
	MaxRequestBodySize int64
	RateLimitPerMinute int
	DenyList           []string
}
