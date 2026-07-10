package config

import (
	"os"
)

// Config holds runtime configuration sourced from the environment.
// AWS + Supabase fields are scaffold-only in the MVP (not used by any handler).
type Config struct {
	Port          string
	AllowedOrigin string

	// AWS Bedrock (scaffold only)
	AWSRegion     string
	BedrockModel  string

	// Supabase (scaffold only)
	SupabaseURL    string
	SupabaseKey    string

	// The News API
	NewsAPIToken string
}

// Load reads config from env vars, applying sensible local defaults.
func Load() Config {
	return Config{
		Port:          getenv("PORT", "8080"),
		AllowedOrigin: getenv("ALLOWED_ORIGIN", "http://localhost:3000"),
		AWSRegion:     getenv("AWS_REGION", "ap-southeast-1"),
		BedrockModel:  getenv("BEDROCK_MODEL_ID", "anthropic.claude-3-5-sonnet-20240620-v1:0"),
		SupabaseURL:   os.Getenv("SUPABASE_URL"),
		SupabaseKey:   os.Getenv("SUPABASE_SERVICE_KEY"),
		NewsAPIToken:  os.Getenv("NEWS_API_TOKEN"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
