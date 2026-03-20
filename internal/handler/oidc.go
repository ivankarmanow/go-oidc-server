package handler

import (
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"html/template"
	"math/big"
	"net/http"
	"oidc-server/internal/domain"
	"oidc-server/internal/service"
	"strings"

	"github.com/go-chi/chi/v5"
)

type OIDCHandler struct {
	Srv           *service.OIDCService
	discoveryJSON []byte
	jwksJSON      []byte
}

type jwkKey struct {
	Kty string `json:"kty"`
	Use string `json:"use"`
	Alg string `json:"alg"`
	Kid string `json:"kid"`
	N   string `json:"n"`
	E   string `json:"e"`
}

type jwkSet struct {
	Keys []jwkKey `json:"keys"`
}

type discoveryDoc struct {
	Issuer                            string   `json:"issuer"`
	AuthorizationEndpoint             string   `json:"authorization_endpoint"`
	TokenEndpoint                     string   `json:"token_endpoint"`
	UserInfoEndpoint                  string   `json:"userinfo_endpoint"`
	JwksUri                           string   `json:"jwks_uri"`
	ResponseTypesSupported            []string `json:"response_types_supported"`
	SubjectTypesSupported             []string `json:"subject_types_supported"`
	IdTokenSigningAlgValuesSupported  []string `json:"id_token_signing_alg_values_supported"`
	ScopesSupported                   []string `json:"scopes_supported"`
	TokenEndpointAuthMethodsSupported []string `json:"token_endpoint_auth_methods_supported"`
	GrantTypesSupported               []string `json:"grant_types_supported"`
	ClaimsSupported                   []string `json:"claims_supported"`
}

func NewOIDCHandler(srv *service.OIDCService, issuer string, pub *rsa.PublicKey) (*OIDCHandler, error) {
	n := base64.RawURLEncoding.EncodeToString(pub.N.Bytes())
	eBig := big.NewInt(int64(pub.E))
	e := base64.RawURLEncoding.EncodeToString(eBig.Bytes())
	jwks, err := json.Marshal(jwkSet{Keys: []jwkKey{{
		Kty: "RSA",
		Use: "sig",
		Alg: "RS256",
		Kid: "1",
		N:   n,
		E:   e,
	}}})
	if err != nil {
		return nil, err
	}

	disc, err := json.Marshal(discoveryDoc{
		Issuer:                issuer,
		AuthorizationEndpoint: issuer + "/authorize",
		TokenEndpoint:         issuer + "/token",
		UserInfoEndpoint:      issuer + "/userinfo",
		JwksUri:               issuer + "/.well-known/jwks.json",
		ResponseTypesSupported:            []string{"code"},
		SubjectTypesSupported:             []string{"public"},
		IdTokenSigningAlgValuesSupported:  []string{"RS256"},
		ScopesSupported:                   []string{"openid", "email", "profile"},
		TokenEndpointAuthMethodsSupported: []string{"client_secret_basic", "client_secret_post"},
		GrantTypesSupported:               []string{"authorization_code", "refresh_token"},
		ClaimsSupported:                   []string{"sub", "iss", "aud", "exp", "iat", "nonce", "email", "name"},
	})
	if err != nil {
		return nil, err
	}

	return &OIDCHandler{Srv: srv, discoveryJSON: disc, jwksJSON: jwks}, nil
}

func (h *OIDCHandler) Register(r chi.Router) {
	r.Get("/", h.ShowLoginForm)
	r.Post("/", h.HandleLogin)
}

type loginFormData struct {
	ClientId     string
	RedirectUri  string
	ResponseType string
	Scope        string
	State        string
	Nonce        string
	Error        string
}

var loginTmpl = template.Must(template.New("login").Parse(`<!DOCTYPE html>
<html lang="ru">
<head>
  <meta charset="UTF-8">
  <title>Войти</title>
  <style>
    body { font-family: sans-serif; max-width: 360px; margin: 80px auto; }
    label { display: block; margin-bottom: 12px; }
    input[type=email], input[type=password] { width: 100%; box-sizing: border-box; padding: 8px; margin-top: 4px; }
    button { width: 100%; padding: 10px; background: #2563eb; color: white; border: none; cursor: pointer; }
    .error { color: #dc2626; margin-bottom: 12px; }
  </style>
</head>
<body>
  <h2>Войти</h2>
  {{if .Error}}<p class="error">{{.Error}}</p>{{end}}
  <form method="POST" action="/authorize">
    <label>Email<input type="email" name="email" required autofocus></label>
    <label>Пароль<input type="password" name="password" required></label>
    <input type="hidden" name="client_id"     value="{{.ClientId}}">
    <input type="hidden" name="redirect_uri"  value="{{.RedirectUri}}">
    <input type="hidden" name="response_type" value="{{.ResponseType}}">
    <input type="hidden" name="scope"         value="{{.Scope}}">
    <input type="hidden" name="state"         value="{{.State}}">
    <input type="hidden" name="nonce"         value="{{.Nonce}}">
    <button type="submit">Войти</button>
  </form>
</body>
</html>`))

func (h *OIDCHandler) ShowLoginForm(w http.ResponseWriter, r *http.Request) {
	params := paramsFromQuery(r)

	if _, err := h.Srv.ValidateClient(r.Context(), params); err != nil {
		Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	renderLoginForm(w, http.StatusOK, loginFormData{
		ClientId:     params.ClientId,
		RedirectUri:  params.RedirectUri,
		ResponseType: params.ResponseType,
		Scope:        params.Scope,
		State:        params.State,
		Nonce:        params.Nonce,
	})
}

func (h *OIDCHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		Error(w, "invalid form", http.StatusBadRequest)
		return
	}

	params := paramsFromForm(r)
	email := r.FormValue("email")
	password := r.FormValue("password")

	redirectURL, err := h.Srv.Authorize(r.Context(), params, email, password)
	if err != nil {
		renderLoginForm(w, http.StatusUnauthorized, loginFormData{
			ClientId:     params.ClientId,
			RedirectUri:  params.RedirectUri,
			ResponseType: params.ResponseType,
			Scope:        params.Scope,
			State:        params.State,
			Nonce:        params.Nonce,
			Error:        err.Error(),
		})
		return
	}

	http.Redirect(w, r, redirectURL, http.StatusFound)
}

func paramsFromQuery(r *http.Request) service.AuthorizeParams {
	return service.AuthorizeParams{
		ClientId:     r.URL.Query().Get("client_id"),
		RedirectUri:  r.URL.Query().Get("redirect_uri"),
		ResponseType: r.URL.Query().Get("response_type"),
		Scope:        r.URL.Query().Get("scope"),
		State:        r.URL.Query().Get("state"),
		Nonce:        r.URL.Query().Get("nonce"),
	}
}

func paramsFromForm(r *http.Request) service.AuthorizeParams {
	return service.AuthorizeParams{
		ClientId:     r.FormValue("client_id"),
		RedirectUri:  r.FormValue("redirect_uri"),
		ResponseType: r.FormValue("response_type"),
		Scope:        r.FormValue("scope"),
		State:        r.FormValue("state"),
		Nonce:        r.FormValue("nonce"),
	}
}

func renderLoginForm(w http.ResponseWriter, status int, data loginFormData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = loginTmpl.Execute(w, data)
}

func (h *OIDCHandler) Token(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		oidcError(w, "invalid_request", "cannot parse form", http.StatusBadRequest)
		return
	}

	clientId, clientSecret := extractClientCredentials(r)

	result, err := h.Srv.HandleTokenRequest(r.Context(), service.TokenRequest{
		GrantType:    r.FormValue("grant_type"),
		ClientId:     clientId,
		ClientSecret: clientSecret,
		Code:         r.FormValue("code"),
		RedirectUri:  r.FormValue("redirect_uri"),
		RefreshToken: r.FormValue("refresh_token"),
	})
	if err != nil {
		var oe *service.OIDCError
		if errors.As(err, &oe) {
			status := http.StatusBadRequest
			if oe.Code == "invalid_client" {
				status = http.StatusUnauthorized
			}
			oidcError(w, oe.Code, oe.Description, status)
		} else {
			oidcError(w, "server_error", err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	JSON(w, map[string]any{
		"access_token":  result.AccessToken,
		"token_type":    "Bearer",
		"expires_in":    result.ExpiresIn,
		"id_token":      result.IDToken,
		"refresh_token": result.RefreshToken,
	}, http.StatusOK)
}

func (h *OIDCHandler) Discovery(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(h.discoveryJSON)
}

func (h *OIDCHandler) JWKS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(h.jwksJSON)
}

func (h *OIDCHandler) UserInfo(w http.ResponseWriter, r *http.Request) {
	token := extractBearerToken(r)
	if token == "" {
		w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
		oidcError(w, "invalid_token", "missing access token", http.StatusUnauthorized)
		return
	}

	claims, err := h.Srv.Jwt.Parse(domain.Token(token))
	if errors.Is(err, domain.TokenExpiredError) {
		w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
		oidcError(w, "invalid_token", "access token expired", http.StatusUnauthorized)
		return
	}
	if err != nil || claims.Type != domain.TokenTypeAccess {
		w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
		oidcError(w, "invalid_token", "invalid access token", http.StatusUnauthorized)
		return
	}

	resp := map[string]any{
		"sub": claims.Subject,
	}
	if claims.Email != "" {
		resp["email"] = claims.Email
	}
	if claims.Name != "" {
		resp["name"] = claims.Name
	}

	w.Header().Set("Content-Type", "application/json")
	JSON(w, resp, http.StatusOK)
}

func extractBearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}
	return ""
}

func extractClientCredentials(r *http.Request) (clientId, clientSecret string) {
	if id, secret, ok := r.BasicAuth(); ok {
		return id, secret
	}
	return r.FormValue("client_id"), r.FormValue("client_secret")
}

func oidcError(w http.ResponseWriter, code, description string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	JSON(w, map[string]string{
		"error":             code,
		"error_description": description,
	}, status)
}
