package models

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var (
	ErrEmptyCart         = errors.New("keranjang kosong")
	ErrInsufficientStock = errors.New("stok tidak cukup")
	ErrInvalidAction     = errors.New("aksi tidak valid")
)

type checkoutItem struct {
	ProductID int64
	Name      string
	Price     int64
	Stock     int
	Qty       int
}

// firstAdminID mengambil id admin pertama sebagai penjual default.
// Bila belum ada admin, checkout tetap berjalan dengan penjual = pembeli.
func firstAdminID(ctx context.Context, tx *sql.Tx, fallback int64) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, `
		SELECT u.id
		FROM users u
		JOIN role r ON r.users_id = u.id
		WHERE r.role = 'Admin'
		ORDER BY u.id
		LIMIT 1`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return fallback, nil
	}
	if err != nil {
		return 0, err
	}
	return id, nil
}

// CheckoutCart mengubah seluruh isi cart user menjadi transaksi.
// mode "buy" langsung memotong stok dengan status Paid.
// mode "preorder" membuat preorder berstatus Waiting tanpa memotong stok.
func CheckoutCart(ctx context.Context, buyerID int64, payment, mode string) error {
	if mode != "buy" && mode != "preorder" {
		return ErrInvalidAction
	}

	tx, err := Db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // aman: no-op setelah Commit

	rows, err := tx.QueryContext(ctx, `
		SELECT c.product_id, p.name, p.price, p.stock, c.qty
		FROM cart c
		JOIN product p ON p.id = c.product_id
		WHERE c.users_id = $1
		ORDER BY c.id`, buyerID)
	if err != nil {
		return err
	}

	var items []checkoutItem
	for rows.Next() {
		var it checkoutItem
		if err := rows.Scan(&it.ProductID, &it.Name, &it.Price, &it.Stock, &it.Qty); err != nil {
			rows.Close()
			return err
		}
		items = append(items, it)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(items) == 0 {
		return ErrEmptyCart
	}

	sellerID, err := firstAdminID(ctx, tx, buyerID)
	if err != nil {
		return err
	}

	for _, it := range items {
		status := "Unpaid"
		if mode == "buy" {
			if it.Qty <= 0 {
				return ErrInvalidAction
			}
			res, err := tx.ExecContext(ctx,
				`UPDATE product SET stock = stock - $1 WHERE id = $2 AND stock >= $1`,
				it.Qty, it.ProductID,
			)
			if err != nil {
				return err
			}
			n, err := res.RowsAffected()
			if err != nil {
				return err
			}
			if n == 0 {
				return fmt.Errorf("%w: %s", ErrInsufficientStock, it.Name)
			}
			status = "Paid"
		}

		var trxID int64
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO "transaction" (payment, seller, buyer, product_id, items, status)
			VALUES ($1::payment_method_enum, $2, $3, $4, $5, $6::transaction_status_enum)
			RETURNING id`,
			payment, sellerID, buyerID, it.ProductID, it.Qty, status,
		).Scan(&trxID); err != nil {
			return err
		}

		if mode == "preorder" {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO preorder (transaction_id, status) VALUES ($1, 'Waiting'::preorder_status_enum)`,
				trxID,
			); err != nil {
				return err
			}
		}
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM cart WHERE users_id = $1`, buyerID); err != nil {
		return err
	}
	return tx.Commit()
}

// ProcessPreorder menyetujui atau membatalkan satu preorder berdasarkan id transaksi.
// Approve memotong stok lalu menandai transaksi Paid; cancel hanya menandai preorder Canceled.
func ProcessPreorder(ctx context.Context, transactionID int64, action string) error {
	if action != "approve" && action != "cancel" {
		return ErrInvalidAction
	}

	tx, err := Db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var status *string
	err = tx.QueryRowContext(ctx,
		`SELECT status::text FROM preorder WHERE transaction_id = $1`, transactionID,
	).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if status == nil || *status != "Waiting" {
		return ErrInvalidAction
	}

	if action == "cancel" {
		if _, err := tx.ExecContext(ctx,
			`UPDATE preorder SET status = 'Canceled'::preorder_status_enum WHERE transaction_id = $1`,
			transactionID,
		); err != nil {
			return err
		}
		return tx.Commit()
	}

	var (
		productID   int64
		productName string
		items       int
	)
	err = tx.QueryRowContext(ctx, `
		SELECT t.product_id, p.name, COALESCE(t.items, 0)
		FROM "transaction" t
		JOIN product p ON p.id = t.product_id
		WHERE t.id = $1`, transactionID,
	).Scan(&productID, &productName, &items)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if items <= 0 {
		return ErrInvalidAction
	}

	res, err := tx.ExecContext(ctx,
		`UPDATE product SET stock = stock - $1 WHERE id = $2 AND stock >= $1`,
		items, productID,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%w: %s", ErrInsufficientStock, productName)
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE "transaction" SET status = 'Paid'::transaction_status_enum WHERE id = $1`,
		transactionID,
	); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE preorder SET status = 'Done'::preorder_status_enum WHERE transaction_id = $1`,
		transactionID,
	); err != nil {
		return err
	}
	return tx.Commit()
}
