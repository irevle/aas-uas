package models

import (
	"context"
	"database/sql"
	"time"
)

// OrderRecord adalah baris transaksi yang sudah di-join dengan produk, pembeli, penjual, dan preorder.
type OrderRecord struct {
	ID             int64
	ProductID      int64
	ProductName    string
	Price          int64
	Items          int
	Payment        string
	PayStatus      string
	PreorderID     *int64
	PreorderStatus *string
	Timestamp      time.Time
	BuyerID        int64
	BuyerName      string
	SellerID       int64
	SellerName     string
	Reviewed       bool
}

const orderSelect = `
	SELECT t.id, t.product_id, p.name, p.price, COALESCE(t.items, 0),
	       COALESCE(t.payment::text, ''), COALESCE(t.status::text, ''),
	       pr.id, pr.status::text,
	       COALESCE(t."timestamp", CURRENT_TIMESTAMP),
	       t.buyer, bu.username, t.seller, su.username,
	       EXISTS (SELECT 1 FROM review rv WHERE rv.users_id = t.buyer AND rv.product_id = t.product_id)
	FROM "transaction" t
	JOIN product p ON p.id = t.product_id
	JOIN users bu ON bu.id = t.buyer
	JOIN users su ON su.id = t.seller
	LEFT JOIN preorder pr ON pr.transaction_id = t.id`

func ListOrdersByBuyer(ctx context.Context, buyerID int64) ([]OrderRecord, error) {
	rows, err := Db.QueryContext(ctx, orderSelect+` WHERE t.buyer = $1 ORDER BY t."timestamp" DESC`, buyerID)
	if err != nil {
		return nil, err
	}
	return scanOrders(rows)
}

// GetOrderByID mengambil satu transaksi lengkap dengan status preorder dan status ulasan.
func GetOrderByID(ctx context.Context, id int64) (*OrderRecord, error) {
	rows, err := Db.QueryContext(ctx, orderSelect+` WHERE t.id = $1`, id)
	if err != nil {
		return nil, err
	}
	orders, err := scanOrders(rows)
	if err != nil {
		return nil, err
	}
	if len(orders) == 0 {
		return nil, ErrNotFound
	}
	return &orders[0], nil
}

func ListAllOrders(ctx context.Context) ([]OrderRecord, error) {
	rows, err := Db.QueryContext(ctx, orderSelect+` ORDER BY t."timestamp" DESC`)
	if err != nil {
		return nil, err
	}
	return scanOrders(rows)
}

func scanOrders(rows *sql.Rows) ([]OrderRecord, error) {
	defer rows.Close()

	var out []OrderRecord
	for rows.Next() {
		var o OrderRecord
		if err := rows.Scan(
			&o.ID, &o.ProductID, &o.ProductName, &o.Price, &o.Items,
			&o.Payment, &o.PayStatus,
			&o.PreorderID, &o.PreorderStatus,
			&o.Timestamp,
			&o.BuyerID, &o.BuyerName, &o.SellerID, &o.SellerName,
			&o.Reviewed,
		); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// Summary berisi agregat untuk dashboard admin.
type Summary struct {
	TotalRevenue int64
	PaidOrders   int64
	WaitingCount int64
	TotalBooks   int64
	TotalUsers   int64
}

func GetSummary(ctx context.Context) (Summary, error) {
	var s Summary
	err := Db.QueryRowContext(ctx, `
		SELECT
			COALESCE((SELECT sum(p.price * COALESCE(t.items, 0))
			          FROM "transaction" t
			          JOIN product p ON p.id = t.product_id
			          WHERE t.status = 'Paid')::bigint, 0),
			(SELECT count(*) FROM "transaction" WHERE status = 'Paid'),
			(SELECT count(*) FROM preorder WHERE status = 'Waiting' OR status IS NULL),
			(SELECT count(*) FROM product),
			(SELECT count(*) FROM users)`,
	).Scan(&s.TotalRevenue, &s.PaidOrders, &s.WaitingCount, &s.TotalBooks, &s.TotalUsers)
	return s, err
}
