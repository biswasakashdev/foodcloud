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
}

func LoadConfig() (*AppConfig, error) {

	godotenv.Load()

	return &AppConfig{
			AppName:            GetEnvOrDefault("APP_NAME", "foodcloud"),
			Port:               GetEnvOrDefault("PORT", "8501"),
			DatabaseURL:        GetRequired("DATABASE_URL"),
			JwtSecret:          GetRequired("JWT_SECRET"),
			GoogleClientID:     GetRequired("GOOGLE_CLIENT_ID"),
			GoogleClientSecret: GetRequired("GOOGLE_CLIENT_SECRET"),
			GoogleRedirectURL:  GetRequired("GOOGLE_REDIRECT_URL"),
		},
		nil

}
