package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"oidc-server/internal/domain"
	"oidc-server/internal/dto"

	"github.com/jmoiron/sqlx"
)

type UserStorage struct {
	db *sqlx.DB
}

func NewUserStorage(db *sqlx.DB) *UserStorage {
	return &UserStorage{db: db}
}

func (st *UserStorage) CreateRight(ctx context.Context, right *dto.RightInput) (*dto.RightOutput, error) {
	rows, err := st.db.NamedQueryContext(ctx, `
		INSERT INTO right (name, type)
		VALUES (:name, :type)
		RETURNING id
	`, right)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var id int
	if rows.Next() {
		err := rows.Scan(&id)
		if err != nil {
			return nil, err
		}
	} else {
		return nil, domain.DBNotFoundError
	}
	return &dto.RightOutput{
		Id:         id,
		RightInput: *right,
	}, nil
}

func (st *UserStorage) AllRights(ctx context.Context) ([]*dto.RightOutput, error) {
	var rights []*dto.RightOutput
	err := st.db.SelectContext(ctx, &rights, "SELECT * FROM right")
	if err != nil {
		return nil, err
	}
	return rights, nil
}

func (st *UserStorage) GetRightById(ctx context.Context, id int) (*dto.RightOutput, error) {
	var right dto.RightOutput
	err := st.db.GetContext(ctx, &right, "SELECT * FROM right WHERE id=?", id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.DBNotFoundError
	} else if err != nil {
		return nil, err
	}
	return &right, nil
}

func (st *UserStorage) GetRightByName(ctx context.Context, name string) (*dto.RightOutput, error) {
	var right dto.RightOutput
	err := st.db.GetContext(ctx, &right, "SELECT * FROM right WHERE name=?", name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.DBNotFoundError
	} else if err != nil {
		return nil, err
	}
	return &right, nil
}

func (st *UserStorage) createUserWithoutRights(ctx context.Context, user *dto.UserDbInput, tx *sqlx.Tx) (*domain.User, error) {
	rows, err := tx.NamedQuery(`
		INSERT INTO user (name, email, password)
		VALUES (:name, :email, :password)
		RETURNING id
	`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var id int
	if rows.Next() {
		err := rows.Scan(&id)
		if err != nil {
			return nil, err
		}
	} else {
		return nil, domain.DBNotFoundError
	}

	return &domain.User{
		Id:       id,
		Name:     user.Name,
		Email:    user.Email,
		Password: user.Password,
		Rights:   user.Rights,
	}, nil
}

func (st *UserStorage) Create(ctx context.Context, user *dto.UserDbInput) (*domain.User, error) {
	tx, err := st.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	userCreated, err := st.createUserWithoutRights(ctx, user, tx)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	if len(user.Rights) == 0 {
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("commit: %w", err)
		}
		return userCreated, nil
	}

	type UserRight struct {
		UserId  int `db:"user_id"`
		RightId int `db:"right_id"`
		Value   any `db:"value"`
	}
	rightsToDb := make([]UserRight, len(user.Rights))
	for i, right := range user.Rights {
		rightsToDb[i] = UserRight{UserId: userCreated.Id, RightId: right.Id, Value: right.Value}
	}

	_, err = tx.NamedExecContext(ctx, `
		INSERT INTO user_right (user_id, right_id, value)
		VALUES (:user_id, :right_id, :value)
	`, rightsToDb)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return userCreated, nil
}

func (st *UserStorage) GetById(ctx context.Context, id int) (*domain.User, error) {
	var user domain.User
	err := st.db.GetContext(ctx, &user, "SELECT * FROM user WHERE id=?", id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.DBNotFoundError
	}
	if err != nil {
		return nil, err
	}
	var rights []domain.Right
	err = st.db.SelectContext(ctx, &rights, `
		SELECT r.id, r.name, r.type, ur.value FROM user_right AS ur 
		    JOIN right AS r ON ur.right_id = r.id 
		    WHERE user_id=?
	`, id)
	if err != nil {
		return nil, err
	}
	user.Rights = rights
	return &user, nil
}

func (st *UserStorage) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	err := st.db.GetContext(ctx, &user, "SELECT * FROM user WHERE email=?", email)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.DBNotFoundError
	}
	if err != nil {
		return nil, err
	}
	var rights []domain.Right
	err = st.db.SelectContext(ctx, &rights, `
		SELECT r.id, r.name, r.type, ur.value FROM user_right AS ur 
		    JOIN right AS r ON ur.right_id = r.id 
		    WHERE user_id=?
	`, user.Id)
	if err != nil {
		return nil, err
	}
	user.Rights = rights
	return &user, nil
}
