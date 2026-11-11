package auth

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"time"
)

//go:embed templates
var templateFS embed.FS

type AuthCode struct {
	Code        string
	ClientID    string
	RedirectURI string
	Subject     string
	ExpiresAt   time.Time
}
type TokenRequest struct {
	GrantType    string `json:"grant_type"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	Code         string `json:"code"`
	RedirectURI  string `json:"redirect_uri"`
	Audience     string `json:"audience"`
}

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
}
type AuthHandler struct {
	errorView *template.Template
	loginView *template.Template
	users     UserRepository
	pass      PasswordHasher
}

func NewAuthHandler(users UserRepository, pass PasswordHasher) *AuthHandler {

	base, err := template.ParseFS(templateFS, "templates/base.html")
	if err != nil {
		panic(fmt.Sprintf("Failed to parse embedded templates: %v", err))
	}
	errTmpl, err := template.Must(base.Clone()).ParseFS(templateFS, "templates/error.html")
	loginTmpl, err := template.Must(base.Clone()).ParseFS(templateFS, "templates/login.html")
	return &AuthHandler{errorView: errTmpl, loginView: loginTmpl, users: users, pass: pass}

}

func (s *AuthHandler) handleAuthorizeGet(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	clientID := q.Get("client_id")
	redirectURI := q.Get("redirect_uri")
	responseType := q.Get("response_type")
	state := q.Get("state")

	if clientID != "web-app" || responseType != "code" || redirectURI == "" {
		_ = s.errorView.ExecuteTemplate(w, "error.html", map[string]string{
			"Title":       "Invalid Request",
			"Message":     "The requested is invalid.",
			"RedirectURL": redirectURI,
			"ButtonText":  "Return to Home",
		})
		return
	}

	_ = s.loginView.ExecuteTemplate(w, "login.html", map[string]string{
		"ClientID":    clientID,
		"RedirectURI": redirectURI,
		"State":       state,
	})
}

func (s *AuthHandler) handleAuthorizePost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	clientID := r.FormValue("client_id")
	redirectURI := r.FormValue("redirect_uri")
	state := r.FormValue("state")
	email := r.FormValue("email")
	password := r.FormValue("password")
	user, err := s.users.FindBy(email)
	if err != nil {
		_ = s.loginView.ExecuteTemplate(w, "login.html", map[string]string{
			"ClientID":    clientID,
			"RedirectURI": redirectURI,
			"State":       state,
			"Error":       "Wrong user or password",
			"Email":       email,
		})
		return
	}
	if !s.pass.Compare(user.PasswordHash, password) {
		_ = s.loginView.ExecuteTemplate(w, "login.html", map[string]string{
			"ClientID":    clientID,
			"RedirectURI": redirectURI,
			"State":       state,
			"Error":       "Wrong user or password",
		})
		return
	}

	// Generate a secure random authorization code
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	code := hex.EncodeToString(b)

	// s.codes[code] = AuthCode{
	// 	Code:        code,
	// 	ClientID:    clientID,
	// 	RedirectURI: redirectURI,
	// 	Subject:     "user|alice-12345",
	// 	ExpiresAt:   time.Now().Add(5 * time.Minute),
	// }

	// Redirect back to client callback
	redirectURL, err := url.Parse(redirectURI)
	if err != nil {
		http.Error(w, "Invalid redirect_uri", http.StatusBadRequest)
		return
	}

	params := redirectURL.Query()
	params.Set("code", code)
	if state != "" {
		params.Set("state", state)
	}
	redirectURL.RawQuery = params.Encode()

	http.Redirect(w, r, redirectURL.String(), http.StatusFound)
}

// POST /oauth/token: Issues tokens for client_credentials, password, and authorization_code
func (s *AuthHandler) handleToken(w http.ResponseWriter, r *http.Request) {
	// var req TokenRequest

	// if r.Header.Get("Content-Type") == "application/json" {
	// 	if err := json.UnmarshalRead(r.Body, &req); err != nil {
	// 		http.Error(w, `{"error":"invalid_request"}`, http.StatusBadRequest)
	// 		return
	// 	}
	// } else {
	// 	_ = r.ParseForm()
	// 	req = TokenRequest{
	// 		GrantType:    r.FormValue("grant_type"),
	// 		ClientID:     r.FormValue("client_id"),
	// 		ClientSecret: r.FormValue("client_secret"),
	// 		Username:     r.FormValue("username"),
	// 		Password:     r.FormValue("password"),
	// 		Code:         r.FormValue("code"),
	// 		RedirectURI:  r.FormValue("redirect_uri"),
	// 		Audience:     r.FormValue("audience"),
	// 	}
	// }

	// var subject string

	// switch req.GrantType {
	// case "authorization_code":
	// 	if req.ClientID != "web-app" || req.ClientSecret != "webapp-secret" {
	// 		http.Error(w, `{"error":"invalid_client"}`, http.StatusUnauthorized)
	// 		return
	// 	}

	// s.mu.Lock()
	// authCode, exists := s.codes[req.Code]
	// if exists {
	// 	// Codes are single-use: delete immediately
	// 	delete(s.codes, req.Code)
	// }
	// s.mu.Unlock()

	// if !exists || time.Now().After(authCode.ExpiresAt) {
	// 	http.Error(w, `{"error":"invalid_grant","error_description":"Code expired or invalid"}`, http.StatusBadRequest)
	// 	return
	// }
	// if authCode.RedirectURI != req.RedirectURI {
	// 	http.Error(w, `{"error":"invalid_grant","error_description":"redirect_uri mismatch"}`, http.StatusBadRequest)
	// 	return
	// }

	// 	// subject = authCode.Subject

	// case "client_credentials":
	// 	if req.ClientID != "m2m-client" || req.ClientSecret != "secret123" {
	// 		http.Error(w, `{"error":"invalid_client"}`, http.StatusUnauthorized)
	// 		return
	// 	}
	// 	subject = req.ClientID + "@clients"

	// case "password":
	// 	if req.Username != "alice" || req.Password != "password123" {
	// 		http.Error(w, `{"error":"invalid_grant"}`, http.StatusUnauthorized)
	// 		return
	// 	}
	// 	subject = "user|alice-12345"

	// default:
	// 	http.Error(w, `{"error":"unsupported_grant_type"}`, http.StatusBadRequest)
	// 	return
	// }

	// audience := req.Audience
	// if audience == "" {
	// 	audience = "https://my-api.example.com"
	// }

	// now := time.Now()
	// claims := jwt.MapClaims{
	// 	"iss":   issuer,
	// 	"sub":   subject,
	// 	"aud":   audience,
	// 	"iat":   now.Unix(),
	// 	"exp":   now.Add(time.Hour).Unix(),
	// 	"scope": "openid profile email",
	// }

	// token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	// token.Header["kid"] = keyID

	// signedToken, err := token.SignedString(s.privateKey)
	// if err != nil {
	// 	http.Error(w, `{"error":"server_error"}`, http.StatusInternalServerError)
	// 	return
	// }

	// w.Header().Set("Content-Type", "application/json")
	// _ = json.NewEncoder(w).Encode(TokenResponse{
	// 	AccessToken: signedToken,
	// 	TokenType:   "Bearer",
	// 	ExpiresIn:   3600,
	// })
}

func (h *AuthHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /authorize", h.handleAuthorizePost)
	mux.HandleFunc("GET /authorize", h.handleAuthorizeGet)
}
