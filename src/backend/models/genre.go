package models

import (
	"context"
	"database/sql"
	"errors"
)

type Genre struct {
	ID    int64   `json:"id"`
	Genre *string `json:"genre"`
}

const genreSelect = `SELECT id, genre FROM genre`

func scanGenre(row *sql.Row) (*Genre, error) {
	var g Genre
	err := row.Scan(&g.ID, &g.Genre)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func scanGenres(rows *sql.Rows) ([]Genre, error) {
	defer rows.Close()
	var out []Genre
	for rows.Next() {
		var g Genre
		if err := rows.Scan(&g.ID, &g.Genre); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func GetGenreByID(ctx context.Context, id int64) (*Genre, error) {
	return scanGenre(Db.QueryRowContext(ctx, genreSelect+` WHERE id = $1`, id))
}

// GetGenreByName mencari genre tanpa membedakan huruf besar/kecil.
func GetGenreByName(ctx context.Context, name string) (*Genre, error) {
	return scanGenre(Db.QueryRowContext(ctx,
		genreSelect+` WHERE lower(genre) = lower($1) LIMIT 1`, name))
}

func ListGenres(ctx context.Context, limit, offset int) ([]Genre, error) {
	rows, err := Db.QueryContext(ctx, genreSelect+` ORDER BY id LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	return scanGenres(rows)
}

func CreateGenre(ctx context.Context, genre *string) (int64, error) {
	var id int64
	err := Db.QueryRowContext(ctx, `INSERT INTO genre (genre) VALUES ($1) RETURNING id`, genre).Scan(&id)
	return id, err
}

func UpdateGenre(ctx context.Context, id int64, genre *string) error {
	res, err := Db.ExecContext(ctx, `UPDATE genre SET genre = $1 WHERE id = $2`, genre, id)
	if err != nil {
		return err
	}
	return affectedOrNotFound(res)
}

func DeleteGenre(ctx context.Context, id int64) error {
	res, err := Db.ExecContext(ctx, `DELETE FROM genre WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return affectedOrNotFound(res)
}
