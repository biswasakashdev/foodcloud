package config

import "github.com/joho/godotenv"

type AppConfig struct {
	AppName            string
	Port               string
	DatabaseURL        string
	JwtSecret          string
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
	EnableGoogleAuth   bool
}

func LoadConfig() (*AppConfig, error) {

	godotenv.Load()
	var enableGoogleAuth bool = false
	googleClientId := GetEnvOrDefault("GOOGLE_CLIENT_ID", "")
	googleClientSecret := GetEnvOrDefault("GOOGLE_CLIENT_SECRET", "")
	GoogleRedirectURL := GetEnvOrDefault("GOOGLE_REDIRECT_URL", "")

	if googleClientId != "" && googleClientSecret != "" && GoogleRedirectURL != "" {
		enableGoogleAuth = true
	}

	return &AppConfig{
			AppName:            GetEnvOrDefault("APP_NAME", "foodcloud"),
			Port:               GetEnvOrDefault("PORT", "8501"),
			DatabaseURL:        GetRequired("DATABASE_URL"),
			JwtSecret:          GetEnvOrDefault("JWT_SECRET", "e27f77c2da16446d45d3d3216f8756599276eddb7de48a173469e486de19dac1"),
			EnableGoogleAuth:   enableGoogleAuth,
			GoogleClientID:     googleClientId,
			GoogleClientSecret: googleClientSecret,
			GoogleRedirectURL:  GoogleRedirectURL,
		},
		nil

}
