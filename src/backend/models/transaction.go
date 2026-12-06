package models

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type Transaction struct {
	ID        int64      `json:"id"`
	Payment   *string    `json:"payment"`
	Seller    int64      `json:"seller"`
	Buyer     int64      `json:"buyer"`
	ProductID int64      `json:"product_id"`
	Items     *int       `json:"items"`
	Status    *string    `json:"status"`
	Timestamp *time.Time `json:"timestamp"`
}

// "transaction" dan "timestamp" adalah keyword SQL, jadi wajib di-quote.
const transactionSelect = `
	SELECT id, payment::text, seller, buyer, product_id, items, status::text, "timestamp"
	FROM "transaction"`

const transactionInsert = `
	INSERT INTO "transaction" (payment, seller, buyer, product_id, items, status, "timestamp")
	VALUES ($1::payment_method_enum, $2, $3, $4, $5, $6::transaction_status_enum, COALESCE($7, CURRENT_TIMESTAMP))
	RETURNING id`

func scanTransaction(row *sql.Row) (*Transaction, error) {
	var t Transaction
	err := row.Scan(&t.ID, &t.Payment, &t.Seller, &t.Buyer, &t.ProductID, &t.Items, &t.Status, &t.Timestamp)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func scanTransactions(rows *sql.Rows) ([]Transaction, error) {
	defer rows.Close()
	var out []Transaction
	for rows.Next() {
		var t Transaction
		if err := rows.Scan(&t.ID, &t.Payment, &t.Seller, &t.Buyer, &t.ProductID, &t.Items, &t.Status, &t.Timestamp); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func GetTransactionByID(ctx context.Context, id int64) (*Transaction, error) {
	return scanTransaction(Db.QueryRowContext(ctx, transactionSelect+` WHERE id = $1`, id))
}

func ListTransactionsByBuyer(ctx context.Context, buyerID int64, limit, offset int) ([]Transaction, error) {
	rows, err := Db.QueryContext(ctx,
		transactionSelect+` WHERE buyer = $1 ORDER BY "timestamp" DESC LIMIT $2 OFFSET $3`,
		buyerID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	return scanTransactions(rows)
}

func ListTransactionsBySeller(ctx context.Context, sellerID int64, limit, offset int) ([]Transaction, error) {
	rows, err := Db.QueryContext(ctx,
		transactionSelect+` WHERE seller = $1 ORDER BY "timestamp" DESC LIMIT $2 OFFSET $3`,
		sellerID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	return scanTransactions(rows)
}

func ListTransactions(ctx context.Context, limit, offset int) ([]Transaction, error) {
	rows, err := Db.QueryContext(ctx,
		transactionSelect+` ORDER BY "timestamp" DESC LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	return scanTransactions(rows)
}

func CreateTransaction(ctx context.Context, t Transaction) (int64, error) {
	var id int64
	err := Db.QueryRowContext(ctx, transactionInsert,
		t.Payment, t.Seller, t.Buyer, t.ProductID, t.Items, t.Status, t.Timestamp,
	).Scan(&id)
	return id, err
}

func UpdateTransactionStatus(ctx context.Context, id int64, status *string) error {
	res, err := Db.ExecContext(ctx,
		`UPDATE "transaction" SET status = $1::transaction_status_enum WHERE id = $2`,
		status, id,
	)
	if err != nil {
		return err
	}
	return affectedOrNotFound(res)
}

func DeleteTransaction(ctx context.Context, id int64) error {
	res, err := Db.ExecContext(ctx, `DELETE FROM "transaction" WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return affectedOrNotFound(res)
}
