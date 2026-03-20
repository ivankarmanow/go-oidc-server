package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"oidc-server/internal/domain"
	"oidc-server/internal/dto"

	"github.com/jmoiron/sqlx"
)

type AuthCodeStorage struct {
	db *sqlx.DB
}

func NewAuthCodeStorage(db *sqlx.DB) *AuthCodeStorage {
	return &AuthCodeStorage{db: db}
}

func (st *AuthCodeStorage) Create(ctx context.Context, input *dto.AuthCodeInput) (*domain.AuthCode, error) {
	rows, err := st.db.QueryContext(ctx, `
		INSERT INTO auth_code (code, client_id, user_id, redirect_uri, scope, nonce, expires_at, used)
		VALUES (?, ?, ?, ?, ?, ?, ?, 0)
		RETURNING id
	`, input.Code, input.ClientId, input.UserId, input.RedirectUri, input.Scope, input.Nonce, input.ExpiresAt.Format("2006-01-02 15:04:05"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var id int
	if rows.Next() {
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
	}
	return &domain.AuthCode{
		Id:          id,
		Code:        input.Code,
		ClientId:    input.ClientId,
		UserId:      input.UserId,
		RedirectUri: input.RedirectUri,
		ExpiresAt:   domain.SQLiteTime{Time: input.ExpiresAt},
	}, nil
}

func (st *AuthCodeStorage) GetByCode(ctx context.Context, code string) (*domain.AuthCode, error) {
	var authCode domain.AuthCode
	err := st.db.GetContext(ctx, &authCode, "SELECT * FROM auth_code WHERE code=?", code)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.DBNotFoundError
	} else if err != nil {
		return nil, err
	}
	return &authCode, nil
}

func (st *AuthCodeStorage) MarkUsed(ctx context.Context, id int) error {
	_, err := st.db.ExecContext(ctx, "UPDATE auth_code SET used=1 WHERE id=?", id)
	return err
}
