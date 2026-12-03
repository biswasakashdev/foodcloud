package routes

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-chi/chi/v5"
	"golang.org/x/oauth2"

	"github.com/biswasakashdev/foodcloud/internal/config"
	"github.com/biswasakashdev/foodcloud/internal/domain/model"
	srvc "github.com/biswasakashdev/foodcloud/internal/domain/service"
	"github.com/biswasakashdev/foodcloud/internal/dtos"
	util "github.com/biswasakashdev/foodcloud/internal/utils"
)

type authHandler struct {
	googleCfg    *oauth2.Config
	authService  *srvc.AuthService
	userService  *srvc.UserService
	oidcVerifier *oidc.IDTokenVerifier
}

func NewAuthHandler(cfg *config.AppConfig, authService *srvc.AuthService, userService *srvc.UserService) chi.Router {

	router := chi.NewRouter()

	authHandle := authHandler{
		authService: authService,
		userService: userService,
	}
	router.Post("/", authHandle.login)
	router.Get("/", authHandle.refreshToken)

	router.Post("/register", authHandle.register)
	router.Delete("/", authHandle.logout)

	if cfg.EnableGoogleAuth {

		/*
		* Configureing oauth2 and openid connect to implmemnent single signin

		 */

		// Initialize OIDC Provider via auto-discovery (fetches keys, endpoints)

		ctx := context.Background()
		provider, err := oidc.NewProvider(ctx, "https://accounts.google.com")

		if err != nil {
			log.Fatalf("Failed to query provider: %v", err)
		}
		router.Route("/google", func(r chi.Router) {
			r.Get("/", authHandle.signInWithGoogle)
			r.Get("/callback", authHandle.handleCallback)
		})

		// Configure OAuth2 endpoints from OIDC provider metadata
		oauthConfig := oauth2.Config{
			ClientID:     cfg.GoogleClientID,
			ClientSecret: cfg.GoogleClientSecret,
			RedirectURL:  cfg.GoogleRedirectURL,
			Endpoint:     provider.Endpoint(),
			Scopes:       []string{oidc.ScopeOpenID, oidc.ScopeProfile, oidc.ScopeEmail},
		}
		router.Route("/oauth2/google", func(r chi.Router) {
			r.Get("/", authHandle.signInWithGoogle)
			r.Get("/callback", authHandle.handleCallback)
		})

		authHandle.googleCfg = &oauthConfig
		authHandle.oidcVerifier = provider.Verifier(&oidc.Config{ClientID: cfg.GoogleClientID})

	}

	return router
}

var (
	ErrorServiceNotAvailable error = errors.New("Currently unavailable")
	ErrorInvlidData          error = errors.New("Invalid data")

	AccessTokenExpiration  = 15 * time.Minute
	RefreshTokenExpiration = 24 * time.Hour
)

/*
*Handle refresh token
 */

func (ah *authHandler) refreshToken(w http.ResponseWriter, r *http.Request) {

	cookie, err := r.Cookie("session_token")
	if err != nil {
		util.BuildErrResponse(w, "Refresh token not found")
		return
	}

	claims, err := ah.authService.VerifyToken(cookie.Value)
	if err != nil {
		util.BuildErrResponse(w, "Invalid refresh token")
		return
	}

	if claims.TokenType != srvc.TokenTypeRefreshToken {
		util.BuildErrResponse(w, "Invalid refresh token type")
		return
	}

	accessToken, err := ah.authService.GenerateToken(claims.UserID, claims.Email, srvc.TokenTypeAccessToken, AccessTokenExpiration)
	if err != nil {
		log.Printf("Failed to generate access token with error: %s", err.Error())
		util.BuildErrResponse(w, ErrorServiceNotAvailable.Error())
		return
	}

	refreshToken, err := ah.authService.GenerateToken(claims.UserID, claims.Email, srvc.TokenTypeRefreshToken, RefreshTokenExpiration)
	if err != nil {
		log.Printf("Failed to generate refresh token with error: %s", err.Error())
		util.BuildErrResponse(w, ErrorServiceNotAvailable.Error())
		return
	}

	sessionToken := http.Cookie{
		Name:     "session_token",
		Value:    refreshToken,
		Path:     "/",
		Expires:  time.Now().Add(RefreshTokenExpiration),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}
	http.SetCookie(w, &sessionToken)

	util.BuildResponseBodyWithCode(w, dtos.LoginUserRes{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, http.StatusOK)
}

/*
* Handles the registration of a new user
 */
func (ah *authHandler) register(w http.ResponseWriter, r *http.Request) {

	defer r.Body.Close()

	var userData dtos.RegisterUserReq
	// Decodes the stream directly into the struct
	err := json.NewDecoder(r.Body).Decode(&userData)
	if err != nil {
		util.BuildErrResponse(w, ErrorInvlidData.Error())
		return
	}

	ctx := r.Context()

	user, err := ah.userService.CreateUser(ctx, userData.FirstName, userData.LastName, userData.Email, userData.Password, "")

	if err != nil {
		util.BuildErrResponse(w, err.Error())
		return
	}

	util.BuildResponseBodyWithCode(w, dtos.RegisterUserRes{
		ID:        user.ID.String(),
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email,
	}, http.StatusCreated)
}

func (ah *authHandler) login(w http.ResponseWriter, r *http.Request) {

	defer r.Body.Close()

	var userData dtos.LoginUserReq
	// Decodes the stream directly into the struct
	err := json.NewDecoder(r.Body).Decode(&userData)
	if err != nil {
		util.BuildErrResponse(w, ErrorInvlidData.Error())
		return
	}

	ctx := r.Context()

	user, err := ah.userService.ValidateUser(ctx, userData.Email, userData.Password)

	if err != nil {
		util.BuildErrResponse(w, err.Error())
		return
	}

	accessToken, err := ah.authService.GenerateToken(user.ID.String(), user.Email, srvc.TokenTypeAccessToken, AccessTokenExpiration)
	if err != nil {
		log.Printf("Failed to generate access token with error: %s", err.Error())
		util.BuildErrResponse(w, ErrorServiceNotAvailable.Error())
		return
	}

	refreshToken, err := ah.authService.GenerateToken(user.ID.String(), user.Email, srvc.TokenTypeRefreshToken, RefreshTokenExpiration)
	if err != nil {
		log.Printf("Failed to generate refresh token with error: %s", err.Error())
		util.BuildErrResponse(w, ErrorServiceNotAvailable.Error())
		return
	}

	sessionToken := http.Cookie{
		Name:     "session_token",
		Value:    refreshToken,
		Path:     "/",
		Expires:  time.Now().Add(RefreshTokenExpiration),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}
	http.SetCookie(w, &sessionToken)

	util.BuildResponseBodyWithCode(w, dtos.LoginUserRes{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, http.StatusOK)

}

/*
* Handle signin with google
 */
func (ah *authHandler) signInWithGoogle(w http.ResponseWriter, r *http.Request) {

	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		http.Error(w, "Failed to generate state", http.StatusInternalServerError)
		return
	}
	state := base64.URLEncoding.EncodeToString(b)

	http.SetCookie(w, &http.Cookie{
		Name:     "oauthstate",
		Value:    state,
		Expires:  time.Now().Add(10 * time.Minute),
		HttpOnly: true,
		Secure:   false, // Set to true in production with HTTPS
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	})
	http.Redirect(w, r, ah.googleCfg.AuthCodeURL(state), http.StatusFound)
}

// Claims represents the identity claims returned in Google's ID token.
type Claims struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	Subject       string `json:"sub"` // Unique Google User ID
}

/*
* Handle callback from google signin
 */
func (ah *authHandler) handleCallback(w http.ResponseWriter, r *http.Request) {
	// Verify CSRF state
	stateCookie, err := r.Cookie("oauthstate")
	if err != nil || r.URL.Query().Get("state") != stateCookie.Value {
		http.Error(w, "Invalid OAuth state", http.StatusBadRequest)
		return
	}

	// Exchange the authorization code for OAuth2 tokens
	oauth2Token, err := ah.googleCfg.Exchange(r.Context(), r.URL.Query().Get("code"))
	if err != nil {
		http.Error(w, "Failed to exchange code: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Extract the raw ID token from OAuth2 token response
	rawIDToken, ok := oauth2Token.Extra("id_token").(string)
	if !ok {
		http.Error(w, "No id_token found in token response", http.StatusInternalServerError)
		return
	}

	// Cryptographically verify ID token signature, expiration, and audience
	idToken, err := ah.oidcVerifier.Verify(r.Context(), rawIDToken)
	if err != nil {
		http.Error(w, "Failed to verify ID token: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Extract user claims
	var claims Claims
	if err := idToken.Claims(&claims); err != nil {
		http.Error(w, "Failed to decode claims: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Verify email is verified by Google
	if !claims.EmailVerified {
		util.BuildErrResponseWithCode(w, "Email not verified by Google", http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	var user *model.User

	// Try to find existing user by email
	user, err = ah.userService.GetUserByEmail(ctx, claims.Email)

	if err != nil {
		// User doesn't exist, create new user
		// For OAuth users, we don't have a password, so we'll generate a random one
		// and store the user. The user will only be able to login via OAuth.
		randomPassword := generateRandomPassword(32)

		firstName := extractFirstName(claims.Name)
		lastName := extractLastName(claims.Name)

		user, err = ah.userService.CreateUser(ctx, claims.Email, firstName, lastName, randomPassword, claims.Picture)

		if err != nil {
			util.BuildErrResponse(w, err.Error())
			return
		}
	}

	// Get user details from response
	userID := user.ID.String()
	email := user.Email

	refreshToken, err := ah.authService.GenerateToken(userID, email, srvc.TokenTypeRefreshToken, RefreshTokenExpiration)
	if err != nil {
		log.Printf("Failed to generate refresh token with error: %s", err.Error())
		util.BuildErrResponse(w, ErrorServiceNotAvailable.Error())
		return
	}

	// Set session cookie with refresh token
	sessionToken := http.Cookie{
		Name:     "session_token",
		Value:    refreshToken,
		Path:     "/",
		Expires:  time.Now().Add(RefreshTokenExpiration),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	}
	http.SetCookie(w, &sessionToken)

	// Clear the oauthstate cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "oauthstate",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/", http.StatusFound)
}

// generateRandomPassword generates a random password for OAuth users
func generateRandomPassword(length int) string {
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		// Fallback to timestamp-based if rand fails
		return fmt.Sprintf("oauth_%d", time.Now().UnixNano())
	}
	return base64.URLEncoding.EncodeToString(b)[:length]
}

// extractFirstName extracts first name from full name
func extractFirstName(fullName string) string {
	parts := strings.Fields(fullName)
	if len(parts) > 0 {
		return parts[0]
	}
	return ""
}

// extractLastName extracts last name from full name
func extractLastName(fullName string) string {
	parts := strings.Fields(fullName)
	if len(parts) > 1 {
		return strings.Join(parts[1:], " ")
	}
	return ""
}

func (ah *authHandler) logout(w http.ResponseWriter, r *http.Request) {

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
	http.Redirect(w, r, "/auth", http.StatusFound)
}
