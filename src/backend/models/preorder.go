package models

import (
	"context"
	"database/sql"
	"errors"
)

type Preorder struct {
	ID            int64   `json:"id"`
	TransactionID int64   `json:"transaction_id"`
	Status        *string `json:"status"`
}

const preorderSelect = `SELECT id, transaction_id, status::text FROM preorder`

func scanPreorder(row *sql.Row) (*Preorder, error) {
	var p Preorder
	err := row.Scan(&p.ID, &p.TransactionID, &p.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func GetPreorderByID(ctx context.Context, id int64) (*Preorder, error) {
	return scanPreorder(Db.QueryRowContext(ctx, preorderSelect+` WHERE id = $1`, id))
}

func GetPreorderByTransactionID(ctx context.Context, transactionID int64) (*Preorder, error) {
	return scanPreorder(Db.QueryRowContext(ctx, preorderSelect+` WHERE transaction_id = $1`, transactionID))
}

func ListPreorders(ctx context.Context, limit, offset int) ([]Preorder, error) {
	rows, err := Db.QueryContext(ctx, preorderSelect+` ORDER BY id LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Preorder
	for rows.Next() {
		var p Preorder
		if err := rows.Scan(&p.ID, &p.TransactionID, &p.Status); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func CreatePreorder(ctx context.Context, transactionID int64, status *string) (int64, error) {
	var id int64
	err := Db.QueryRowContext(ctx,
		`INSERT INTO preorder (transaction_id, status) VALUES ($1, $2::preorder_status_enum) RETURNING id`,
		transactionID, status,
	).Scan(&id)
	return id, err
}

func UpdatePreorderStatus(ctx context.Context, id int64, status *string) error {
	res, err := Db.ExecContext(ctx,
		`UPDATE preorder SET status = $1::preorder_status_enum WHERE id = $2`,
		status, id,
	)
	if err != nil {
		return err
	}
	return affectedOrNotFound(res)
}

func DeletePreorder(ctx context.Context, id int64) error {
	res, err := Db.ExecContext(ctx, `DELETE FROM preorder WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return affectedOrNotFound(res)
}
