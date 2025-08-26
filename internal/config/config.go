// config/config.go
package config

type Config struct {
	Server struct {
		Port      string
		Mode      string
		Debug     bool
		APIPrefix string
	}
	Database struct {
		Host     string
		Port     string
		User     string
		Password string
		Name     string
		SSLMode  string
		URL      string
	}
	Redis struct {
		Host     string
		Port     string
		Password string
		DB       int
		URL      string
	}
	CORS struct {
		AllowedOrigins string
		AllowedMethods string
		AllowedHeaders string
		ExposedHeaders string
		MaxAge         int
	}
	Logging struct {
		Level  string
		Format string
	}
	Auth struct {
		SecretKey string
	}
	OAuth struct {
		Google struct {
			ClientID     string
			ClientSecret string
			RedirectURL  string
		}
		Instagram struct {
			ClientID     string
			ClientSecret string
			RedirectURL  string
		}
	}
	LLM struct {
		CLIPath      string
		ModelPath    string
		Threads      int
		GPULayers    int
		MaxTokens    int
		Temperature  float64
		TopP         float64
		TopK         int
		SystemPrompt string
		TimeoutSec   int
	}
}
