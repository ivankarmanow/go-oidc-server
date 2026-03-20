package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"oidc-server/internal/domain"
)

type response struct {
	Status bool `json:"status"`
	Result any  `json:"result"`
	Error  any  `json:"error"`
}

func JSON(w http.ResponseWriter, v any, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func parseJSON(r *http.Request, to any) error {
	err := json.NewDecoder(r.Body).Decode(to)
	if err != nil {
		return err
	}
	return nil
}

func Response(w http.ResponseWriter, v any, status int) {
	JSON(w, response{true, v, nil}, status)
}

func ResponseOK(w http.ResponseWriter, v any) {
	Response(w, v, http.StatusOK)
}

func Error(w http.ResponseWriter, msg any, status int) {
	JSON(w, response{false, nil, msg}, status)
}

func ClaimsFromContext(ctx context.Context) (*domain.TokenClaims, bool) {
	claims, ok := ctx.Value("user_claims").(*domain.TokenClaims)
	return claims, ok
}
