package models

import (
	"context"
	"database/sql"
	"errors"
)

var ErrNotFound = errors.New("data tidak ditemukan")

type User struct {
	ID       int64   `json:"id"`
	Username string  `json:"username"`
	Password string  `json:"-"`
	Email    *string `json:"email"`
	Photo    *string `json:"photo"`
	Role     string  `json:"role"`
}

const userSelect = `
	SELECT u.id, u.username, u.password, u.email, u.photo,
	       COALESCE(r.role::text, 'User')
	FROM users u
	LEFT JOIN role r ON r.users_id = u.id`

func scanUser(row *sql.Row) (*User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Username, &u.Password, &u.Email, &u.Photo, &u.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func GetUserByID(ctx context.Context, id int64) (*User, error) {
	return scanUser(Db.QueryRowContext(ctx, userSelect+` WHERE u.id = $1`, id))
}

func GetUserByUsername(ctx context.Context, username string) (*User, error) {
	return scanUser(Db.QueryRowContext(ctx, userSelect+` WHERE u.username = $1`, username))
}

func CreateUser(ctx context.Context, username, passwordHash string, email *string, role string) (int64, error) {
	tx, err := Db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() // aman: no-op setelah Commit

	var id int64
	err = tx.QueryRowContext(ctx,
		`INSERT INTO users (username, password, email) VALUES ($1, $2, $3) RETURNING id`,
		username, passwordHash, email,
	).Scan(&id)
	if err != nil {
		return 0, err
	}

	if _, err = tx.ExecContext(ctx,
		`INSERT INTO role (users_id, role) VALUES ($1, $2)`, id, role,
	); err != nil {
		return 0, err
	}

	return id, tx.Commit()
}

func CountUsers(ctx context.Context) (int64, error) {
	var n int64
	err := Db.QueryRowContext(ctx, `SELECT count(*) FROM users`).Scan(&n)
	return n, err
}

func ListUsers(ctx context.Context) ([]User, error) {
	rows, err := Db.QueryContext(ctx, userSelect+` ORDER BY u.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Password, &u.Email, &u.Photo, &u.Role); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func UpdateUser(ctx context.Context, id int64, email, photo *string) error {
	res, err := Db.ExecContext(ctx,
		`UPDATE users SET email = $1, photo = $2 WHERE id = $3`,
		email, photo, id,
	)
	if err != nil {
		return err
	}
	return affectedOrNotFound(res)
}

// DeleteUser menghapus role lalu user dalam satu transaksi (FK role.users_id NO ACTION).
func DeleteUser(ctx context.Context, id int64) error {
	tx, err := Db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM role WHERE users_id = $1`, id); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}
