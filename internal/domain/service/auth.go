package service

import (
	"errors"
	"fmt"
	"time"

	cnfg "github.com/biswasakashdev/foodcloud/internal/config"

	"github.com/golang-jwt/jwt/v5"
)

const (
	TokenTypeAccessToken  = "access"
	TokenTypeRefreshToken = "refresh"
)

type AuthService struct {
	secretKey string
}

func NewAuthService(config *cnfg.AppConfig) *AuthService {

	return &AuthService{
		secretKey: config.JwtSecret,
	}
}

type TokenClaims struct {
	UserID    string `json:"user_id"`
	Email     string `json:"email"`
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

func (as *AuthService) GenerateToken(userID, email, tokenType string, expiration time.Duration) (string, error) {
	claims := TokenClaims{
		UserID:    userID,
		Email:     email,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiration)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(as.secretKey))
}

/*
* Verifies the token and returns the claims
 */
func (as *AuthService) VerifyToken(tokenString string) (*TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &TokenClaims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(as.secretKey), nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*TokenClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token claims")
}
