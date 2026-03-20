package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"oidc-server/internal/domain"
	"oidc-server/internal/dto"
	"strings"

	"github.com/jmoiron/sqlx"
)

type RefreshTokenStorage struct {
	db *sqlx.DB
}

func NewRefreshTokenStorage(db *sqlx.DB) *RefreshTokenStorage {
	return &RefreshTokenStorage{db: db}
}

func (st *RefreshTokenStorage) Create(ctx context.Context, tokenInput *dto.RefreshTokenInput) (*domain.RefreshToken, error) {
	rows, err := st.db.QueryContext(ctx, `
		INSERT INTO refresh_token (token, user_id, client_id, scope, expires_at, revoked, used)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		RETURNING id, created_at
	`, tokenInput.Token, tokenInput.UserId, tokenInput.ClientId, strings.Join(tokenInput.Scope, ";"), tokenInput.Expires.Format("2006-01-02 15:04:05"), 0, 0)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var id int
	var createdAt domain.SQLiteTime
	if rows.Next() {
		if err := rows.Scan(&id, &createdAt); err != nil {
			return nil, err
		}
	}
	return &domain.RefreshToken{
		Id:        id,
		Token:     tokenInput.Token,
		UserId:    tokenInput.UserId,
		ClientId:  tokenInput.ClientId,
		Scope:     tokenInput.Scope,
		Used:      false,
		Revoked:   false,
		CreatedAt: createdAt,
		ExpiresAt: domain.SQLiteTime{Time: tokenInput.Expires},
	}, nil
}

func (st *RefreshTokenStorage) GetById(ctx context.Context, id int) (*domain.RefreshToken, error) {
	var refreshToken domain.RefreshToken
	err := st.db.GetContext(ctx, &refreshToken, "SELECT * FROM refresh_token WHERE id=?", id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.DBNotFoundError
	} else if err != nil {
		return nil, err
	}
	return &refreshToken, nil
}

func (st *RefreshTokenStorage) GetByToken(ctx context.Context, token string) (*domain.RefreshToken, error) {
	var refreshToken domain.RefreshToken
	err := st.db.GetContext(ctx, &refreshToken, "SELECT * FROM refresh_token WHERE token=?", token)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.DBNotFoundError
	} else if err != nil {
		return nil, err
	}
	return &refreshToken, nil
}

func (st *RefreshTokenStorage) Expire(ctx context.Context, id int) error {
	_, err := st.db.ExecContext(ctx, "UPDATE refresh_token SET used=1 WHERE id=?", id)
	return err
}
