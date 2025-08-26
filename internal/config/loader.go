// config/loader.go
package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func LoadConfig() (*Config, error) {

	if os.Getenv("DOCKER_ENV") != "true" {
		if err := loadEnvFile(); err != nil {
			// Log the error but don't fail immediately,
			// as env vars might still be provided directly (e.g., from host shell)
			fmt.Fprintf(os.Stderr, "Warning: Could not load local .env file (this is expected if running in Docker): %v\n", err)
			// If you want to strictly enforce a .env file locally, you could return an error here:
			// return nil, fmt.Errorf("failed to load environment file for local execution: %w", err)
		}
	}

	cfg := &Config{}

	// Server
	cfg.Server.Port = getEnv("APP_PORT", "8080")
	cfg.Server.Mode = getEnv("APP_ENV", "development")
	cfg.Server.Debug = getEnvAsBool("APP_DEBUG", true)
	cfg.Server.APIPrefix = getEnv("API_PREFIX", "/api/v1")

	// DB
	cfg.Database.Host = getEnv("DB_HOST", "localhost")
	cfg.Database.Port = getEnv("DB_PORT", "5432")
	cfg.Database.User = getEnv("DB_USER", "postgres")
	cfg.Database.Password = getEnv("DB_PASSWORD", "postgres")
	cfg.Database.Name = getEnv("DB_NAME", "test")
	cfg.Database.SSLMode = getEnv("DB_SSL_MODE", "disable")
	cfg.Database.URL = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.Name, cfg.Database.SSLMode)

	// Redis
	cfg.Redis.Host = getEnv("REDIS_HOST", "localhost")
	cfg.Redis.Port = getEnv("REDIS_PORT", "6379")
	cfg.Redis.Password = getEnv("REDIS_PASSWORD", "")
	cfg.Redis.DB = getEnvAsInt("REDIS_DB", 0)
	cfg.Redis.URL = getEnv("REDIS_URL", fmt.Sprintf("redis://%s:%s", cfg.Redis.Host, cfg.Redis.Port))

	// CORS
	cfg.CORS.AllowedOrigins = getEnv("CORS_ALLOWED_ORIGINS", "*")
	cfg.CORS.AllowedMethods = getEnv("CORS_ALLOWED_METHODS", "GET,POST,PUT,DELETE,OPTIONS,PATCH")
	cfg.CORS.AllowedHeaders = getEnv("CORS_ALLOWED_HEADERS", "Content-Type,Content-Length,Accept-Encoding,X-CSRF-Token,Authorization,accept,origin,Cache-Control,X-Requested-With")
	cfg.CORS.ExposedHeaders = getEnv("CORS_EXPOSED_HEADERS", "Content-Length,Content-Type,Authorization")
	cfg.CORS.MaxAge = getEnvAsInt("CORS_MAX_AGE", 86400)

	// Logging
	cfg.Logging.Level = getEnv("LOG_LEVEL", "debug")
	cfg.Logging.Format = getEnv("LOG_FORMAT", "json")

	cfg.Auth.SecretKey = getEnv("AUTH_SECRET_KEY", "supersecretkey")

	// LLM defaults are tailored for local llama.cpp usage
	cfg.LLM.CLIPath = getEnv("LLM_CLI_PATH", "/Users/apple/projects/llama/llama.cpp/build/bin/llama-cli")
	cfg.LLM.ModelPath = getEnv("LLM_MODEL_PATH", "/Users/apple/models/llm/llama-2-7b-instruct.Q4_K_M.gguf")
	cfg.LLM.Threads = getEnvAsInt("LLM_THREADS", 6)
	cfg.LLM.GPULayers = getEnvAsInt("LLM_N_GPU_LAYERS", 33)
	cfg.LLM.MaxTokens = getEnvAsInt("LLM_MAX_TOKENS", 512)
	cfg.LLM.Temperature = getEnvAsFloat("LLM_TEMPERATURE", 0.8)
	cfg.LLM.TopP = getEnvAsFloat("LLM_TOP_P", 0.95)
	cfg.LLM.TopK = getEnvAsInt("LLM_TOP_K", 40)
	cfg.LLM.SystemPrompt = getEnv("LLM_SYSTEM_PROMPT", "You are a helpful assistant.")
	cfg.LLM.TimeoutSec = getEnvAsInt("LLM_TIMEOUT_SEC", 60)

	return cfg, nil
}

func loadEnvFile() error {
	// Allows overriding the environment file name via an environment variable.
	// Default to "dev" if APP_ENV_FILE is not set.
	env := "dev"

	envFile := fmt.Sprintf("configs/%s.env", env)

	// Check if the file exists before attempting to load to provide a clear error message.
	if _, err := os.Stat(envFile); os.IsNotExist(err) {
		return fmt.Errorf("env file not found: %s", envFile)
	}

	err := godotenv.Load(envFile)
	if err != nil {
		return fmt.Errorf("failed to load environment file %s: %w", envFile, err)
	}

	return nil
}
