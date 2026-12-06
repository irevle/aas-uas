package models

import (
	"context"
	"database/sql"
	"errors"
)

type Role struct {
	ID      int64  `json:"id"`
	UsersID int64  `json:"users_id"`
	Role    string `json:"role"`
}

const roleSelect = `SELECT id, users_id, role::text FROM role`

func scanRole(row *sql.Row) (*Role, error) {
	var r Role
	err := row.Scan(&r.ID, &r.UsersID, &r.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// GetRoleByUsersID mengambil role milik satu user (UNIQUE(users_id), maksimal satu baris).
func GetRoleByUsersID(ctx context.Context, usersID int64) (*Role, error) {
	return scanRole(Db.QueryRowContext(ctx, roleSelect+` WHERE users_id = $1`, usersID))
}

func GetRoleByID(ctx context.Context, id int64) (*Role, error) {
	return scanRole(Db.QueryRowContext(ctx, roleSelect+` WHERE id = $1`, id))
}

func ListRoles(ctx context.Context) ([]Role, error) {
	rows, err := Db.QueryContext(ctx, roleSelect+` ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Role
	for rows.Next() {
		var r Role
		if err := rows.Scan(&r.ID, &r.UsersID, &r.Role); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// UpsertRole menetapkan role user; membuat baris baru bila belum ada.
func UpsertRole(ctx context.Context, usersID int64, role string) error {
	_, err := Db.ExecContext(ctx, `
		INSERT INTO role (users_id, role) VALUES ($1, $2::user_role_enum)
		ON CONFLICT (users_id) DO UPDATE SET role = EXCLUDED.role`,
		usersID, role,
	)
	return err
}

func CreateRole(ctx context.Context, usersID int64, role string) (int64, error) {
	var id int64
	err := Db.QueryRowContext(ctx,
		`INSERT INTO role (users_id, role) VALUES ($1, $2::user_role_enum) RETURNING id`,
		usersID, role,
	).Scan(&id)
	return id, err
}

func UpdateRole(ctx context.Context, id int64, role string) error {
	res, err := Db.ExecContext(ctx,
		`UPDATE role SET role = $1::user_role_enum WHERE id = $2`, role, id,
	)
	if err != nil {
		return err
	}
	return affectedOrNotFound(res)
}

func DeleteRole(ctx context.Context, id int64) error {
	res, err := Db.ExecContext(ctx, `DELETE FROM role WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return affectedOrNotFound(res)
}
