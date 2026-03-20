package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"test-client/internal/oidc"
	"test-client/internal/session"
)

type Handler struct {
	oidcClient *oidc.Client
	sessions   *session.Store
}

func New(oidcClient *oidc.Client, sessions *session.Store) *Handler {
	return &Handler{oidcClient: oidcClient, sessions: sessions}
}

func (h *Handler) AuthURL(w http.ResponseWriter, r *http.Request) {
	state := randomHex(16)
	nonce := randomHex(16)

	id, sess := h.sessions.Create()
	sess.State = state
	sess.Nonce = nonce
	h.sessions.SetCookie(w, id)

	url := h.oidcClient.AuthURL(state, nonce)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"url": url})
}

func (h *Handler) Callback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")

	if code == "" || state == "" {
		http.Error(w, "missing code or state", http.StatusBadRequest)
		return
	}

	sess := h.sessions.GetFromRequest(r)
	if sess == nil || sess.State != state {
		http.Error(w, "invalid state", http.StatusBadRequest)
		return
	}

	tokenResp, err := h.oidcClient.ExchangeCode(r.Context(), code)
	if err != nil {
		log.Printf("code exchange failed: %v", err)
		http.Error(w, "code exchange failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	sess.AccessToken = tokenResp.AccessToken
	sess.RefreshToken = tokenResp.RefreshToken
	sess.IDToken = tokenResp.IDToken
	sess.State = ""

	http.Redirect(w, r, "/", http.StatusFound)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	sess := h.sessions.GetFromRequest(r)
	if sess == nil || sess.AccessToken == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	claims, err := oidc.DecodeAccessToken(sess.AccessToken)
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(claims)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		h.sessions.Delete(cookie.Value)
	}
	h.sessions.ClearCookie(w)
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SPA() http.HandlerFunc {
	distPath := filepath.Join("frontend", "dist")

	if _, err := os.Stat(distPath); os.IsNotExist(err) {
		return func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "frontend not built. Run: cd frontend && npm install && npm run build", http.StatusInternalServerError)
		}
	}

	dist := os.DirFS(distPath)
	fileServer := http.FileServerFS(dist)

	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/" {
			path = "index.html"
		} else {
			path = path[1:]
		}

		if _, err := fs.Stat(dist, path); err == nil {
			fileServer.ServeHTTP(w, r)
			return
		}

		r.URL.Path = "/"
		fileServer.ServeHTTP(w, r)
	}
}

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
