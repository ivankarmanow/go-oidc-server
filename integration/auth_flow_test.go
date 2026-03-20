package integration_test

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"

	"github.com/go-chi/chi/v5"
	"oidc-server/internal/handler"
	"oidc-server/internal/infra"
	sqlitestorage "oidc-server/internal/infra/storage/sqlite"
	"oidc-server/internal/middleware"
	"oidc-server/internal/service"
)

const testSchema = `
CREATE TABLE user (
    id       integer NOT NULL PRIMARY KEY AUTOINCREMENT,
    name     text    NOT NULL,
    email    text    NOT NULL UNIQUE,
    password text    NOT NULL
);
CREATE TABLE right (
    id   integer NOT NULL PRIMARY KEY AUTOINCREMENT,
    name text    NOT NULL UNIQUE,
    type text    NOT NULL
);
CREATE TABLE user_right (
    id       integer NOT NULL PRIMARY KEY AUTOINCREMENT,
    user_id  integer NOT NULL,
    right_id integer NOT NULL,
    value    ANY
);
CREATE TABLE refresh_token (
    id         integer NOT NULL PRIMARY KEY AUTOINCREMENT,
    token      text    NOT NULL UNIQUE,
    user_id    integer NOT NULL,
    client_id  integer NOT NULL,
    scope      text,
    used       integer NOT NULL DEFAULT 0,
    revoked    integer NOT NULL DEFAULT 0,
    created_at text    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at text    NOT NULL
);
CREATE TABLE client (
    id            integer NOT NULL PRIMARY KEY AUTOINCREMENT,
    name          text    NOT NULL,
    client_id     text    NOT NULL UNIQUE,
    client_secret text    NOT NULL,
    redirect_urls text,
    scopes        text,
    created_at    text    NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`

func newTestServer(t *testing.T, accessTokenTTL time.Duration) *httptest.Server {
	t.Helper()

	tmpFile := filepath.Join(t.TempDir(), "test.sqlite")
	db, err := sqlx.Open("sqlite", "file:"+tmpFile+"?_time_format=sqlite")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	for _, stmt := range strings.Split(testSchema, ";") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("schema: %v\nSQL: %s", err, stmt)
		}
	}

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}

	tokenManager := infra.NewJwtManager(privateKey)
	userStorage := sqlitestorage.NewUserStorage(db)
	refreshStorage := sqlitestorage.NewRefreshTokenStorage(db)

	authSvc := &service.AuthService{
		RefreshRepo:    refreshStorage,
		UserRepo:       userStorage,
		Jwt:            tokenManager,
		AccessTokenTTL: accessTokenTTL,
	}
	userSvc := &service.UserService{Repo: userStorage}

	mw := middleware.New(authSvc)
	authH := &handler.AuthHandler{Srv: authSvc}
	userH := &handler.UserHandler{Srv: userSvc}
	resourceH := &handler.ResourceHandler{}

	r := chi.NewRouter()
	r.Use(chimw.Recoverer)
	r.Route("/user", func(r chi.Router) { userH.Register(r) })
	r.Route("/auth", func(r chi.Router) { authH.Register(r) })
	r.Route("/resource", func(r chi.Router) {
		resourceH.RequireAuth = mw.RequireAuth
		resourceH.Register(r)
	})

	srv := httptest.NewServer(r)
	t.Cleanup(func() {
		srv.Close()
		db.Close()
	})
	return srv
}

type testClient struct {
	base   string
	client *http.Client
	t      *testing.T
}

func newTestClient(t *testing.T, srv *httptest.Server) *testClient {
	return &testClient{base: srv.URL, client: srv.Client(), t: t}
}

func (c *testClient) post(path string, body any, headers map[string]string) (int, map[string]any) {
	c.t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPost, c.base+path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		c.t.Fatalf("POST %s: %v", path, err)
	}
	defer resp.Body.Close()
	var result map[string]any
	json.NewDecoder(resp.Body).Decode(&result)
	return resp.StatusCode, result
}

func (c *testClient) get(path string, token string) (int, map[string]any) {
	c.t.Helper()
	req, _ := http.NewRequest(http.MethodGet, c.base+path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		c.t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	var result map[string]any
	json.NewDecoder(resp.Body).Decode(&result)
	return resp.StatusCode, result
}

func TestAuthFlow(t *testing.T) {
	const accessTokenTTL = 2 * time.Second

	srv := newTestServer(t, accessTokenTTL)
	client := newTestClient(t, srv)

	// 1. Создать пользователя
	t.Log("шаг 1: создание пользователя")
	status, body := client.post("/user/create", map[string]any{
		"Name":     "Test User",
		"Email":    "test@example.com",
		"Password": "secret123",
		"Rights":   []any{},
	}, nil)
	if status != http.StatusCreated {
		t.Fatalf("создание пользователя: ожидался 201, получен %d: %v", status, body)
	}

	// 2. Авторизоваться и получить оба токена
	t.Log("шаг 2: авторизация")
	status, body = client.post("/auth/", map[string]any{
		"email":    "test@example.com",
		"password": "secret123",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("авторизация: ожидался 200, получен %d: %v", status, body)
	}
	result, _ := body["result"].(map[string]any)
	accessToken, _ := result["access_token"].(string)
	refreshToken, _ := result["refresh_token"].(string)
	if accessToken == "" || refreshToken == "" {
		t.Fatalf("авторизация: токены отсутствуют в ответе: %v", body)
	}
	t.Logf("access token получен (TTL=%v), refresh token получен", accessTokenTTL)

	// 3. Access token рабочий — /resource/auth должен вернуть 200
	t.Log("шаг 3: проверка access token")
	status, _ = client.get("/resource/auth", accessToken)
	if status != http.StatusOK {
		t.Fatalf("/resource/auth с валидным токеном: ожидался 200, получен %d", status)
	}

	// 4. Ждём истечения access token
	wait := accessTokenTTL + 500*time.Millisecond
	t.Logf("шаг 4: ждём %v истечения access token...", wait)
	time.Sleep(wait)

	// 5. Access token истёк — /resource/auth должен вернуть 401
	t.Log("шаг 5: проверка что истёкший access token отклоняется")
	status, _ = client.get("/resource/auth", accessToken)
	if status != http.StatusUnauthorized {
		t.Fatalf("/resource/auth с истёкшим токеном: ожидался 401, получен %d", status)
	}

	// 6. Получить новую пару токенов через refresh_token
	t.Log("шаг 6: обновление токенов через refresh")
	status, body = client.post("/auth/refresh", map[string]any{
		"refresh_token": refreshToken,
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("refresh: ожидался 200, получен %d: %v", status, body)
	}
	result, _ = body["result"].(map[string]any)
	newAccessToken, _ := result["access_token"].(string)
	newRefreshToken, _ := result["refresh_token"].(string)
	if newAccessToken == "" || newRefreshToken == "" {
		t.Fatalf("refresh: новые токены отсутствуют в ответе: %v", body)
	}

	// 7. Новый access token рабочий
	t.Log("шаг 7: проверка нового access token")
	status, _ = client.get("/resource/auth", newAccessToken)
	if status != http.StatusOK {
		t.Fatalf("/resource/auth с новым токеном: ожидался 200, получен %d", status)
	}

	// 8. Старый refresh token должен быть отклонён (token rotation)
	t.Log("шаг 8: проверка что старый refresh token отклоняется (rotation)")
	status, _ = client.post("/auth/refresh", map[string]any{
		"refresh_token": refreshToken,
	}, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("повторное использование refresh token: ожидался 401, получен %d", status)
	}

	t.Log("все шаги пройдены успешно")
}
