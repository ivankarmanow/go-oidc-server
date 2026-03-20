package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"oidc-server/internal/domain"
	"oidc-server/internal/dto"

	"github.com/jmoiron/sqlx"
)

type ClientStorage struct {
	db *sqlx.DB
}

func NewClientStorage(db *sqlx.DB) *ClientStorage {
	return &ClientStorage{db: db}
}

func (st *ClientStorage) Create(ctx context.Context, client dto.ClientInput, secret string) (int, error) {
	rows, err := st.db.QueryContext(ctx, `
		INSERT INTO client (name, client_id, client_secret, redirect_urls, scopes)
		VALUES (?, ?, ?, ?, ?)
		RETURNING id
	`, client.Name, client.ClientId, secret, client.RedirectUrls.String(), client.Scopes.String())
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var id int
	if rows.Next() {
		err := rows.Scan(&id)
		if err != nil {
			return 0, err
		}
	}
	return id, nil
}

func (st *ClientStorage) GetById(ctx context.Context, id int) (*domain.Client, error) {
	var client domain.Client
	err := st.db.GetContext(ctx, &client, "SELECT * FROM client WHERE id=?", id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.DBNotFoundError
	} else if err != nil {
		return nil, err
	}
	return &client, nil
}

func (st *ClientStorage) GetByClientId(ctx context.Context, clientId string) (*domain.Client, error) {
	var client domain.Client
	err := st.db.GetContext(ctx, &client, "SELECT * FROM client WHERE client_id=?", clientId)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.DBNotFoundError
	} else if err != nil {
		return nil, err
	}
	return &client, nil
}

func (st *ClientStorage) GetAll(ctx context.Context) ([]*domain.Client, error) {
	var clients []*domain.Client
	err := st.db.SelectContext(ctx, &clients, "SELECT * FROM client")
	if err != nil {
		return nil, err
	}
	return clients, nil
}
