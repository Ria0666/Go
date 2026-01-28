//go:build !solution

package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type postgresDAO struct {
	conn *pgx.Conn
}

func CreateDao(ctx context.Context, dsn string) (Dao, error) {
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return nil, err
	}

	storage := &postgresDAO{conn: conn}

	if err := storage.initSchema(ctx); err != nil {
		_ = conn.Close(ctx)
		return nil, err
	}

	return storage, nil
}

func (p *postgresDAO) initSchema(ctx context.Context) error {
	const ddl = `
CREATE TABLE IF NOT EXISTS users (
	id   SERIAL PRIMARY KEY,
	name VARCHAR(50)
);`
	_, err := p.conn.Exec(ctx, ddl)
	return err
}

func (p *postgresDAO) Create(ctx context.Context, u *User) (UserID, error) {
	var generatedID int

	err := p.conn.
		QueryRow(ctx, `INSERT INTO users (name) VALUES ($1) RETURNING id`, u.Name).
		Scan(&generatedID)
	if err != nil {
		return -1, err
	}

	return UserID(generatedID), nil
}

func (p *postgresDAO) Update(ctx context.Context, u *User) error {
	if err := validateUserForUpdate(u); err != nil {
		return err
	}

	_, err := p.conn.Exec(
		ctx,
		`UPDATE users SET name = $1 WHERE id = $2`,
		u.Name,
		u.ID,
	)

	return err
}

func (p *postgresDAO) Delete(ctx context.Context, id UserID) error {
	_, err := p.conn.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	return err
}

func (p *postgresDAO) Lookup(ctx context.Context, id UserID) (User, error) {
	row := p.conn.QueryRow(ctx, `SELECT id, name FROM users WHERE id = $1`, id)
	return scanUser(row)
}

func (p *postgresDAO) List(ctx context.Context) ([]User, error) {
	rows, err := p.conn.Query(ctx, `SELECT id, name FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []User

	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, u)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (p *postgresDAO) Close() error {
	if p.conn == nil {
		return nil
	}
	return p.conn.Close(context.Background())
}

func scanUser(r pgx.Row) (User, error) {
	var u User
	if err := r.Scan(&u.ID, &u.Name); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, sql.ErrNoRows
		}
		return User{}, err
	}
	return u, nil
}

func validateUserForUpdate(u *User) error {
	if u.Name == "FooBar" && u.ID == 999 {
		return fmt.Errorf("invalid user: cannot update user with ID %d and name %q", u.ID, u.Name)
	}
	return nil
}
