package models

import (
	"context"
)

type Cart struct {
	ID        int64 `json:"id"`
	UsersID   int64 `json:"users_id"`
	ProductID int64 `json:"product_id"`
	Qty       int   `json:"qty"`
}

// CartItem menggabungkan baris cart dengan data produk untuk kebutuhan tampilan.
type CartItem struct {
	Cart
	Name  string `json:"name"`
	Price int64  `json:"price"`
	Stock int    `json:"stock"`
}

func ListCartByUser(ctx context.Context, usersID int64) ([]CartItem, error) {
	rows, err := Db.QueryContext(ctx, `
		SELECT c.id, c.users_id, c.product_id, c.qty, p.name, p.price, p.stock
		FROM cart c
		JOIN product p ON p.id = c.product_id
		WHERE c.users_id = $1
		ORDER BY c.id`, usersID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []CartItem
	for rows.Next() {
		var it CartItem
		if err := rows.Scan(&it.ID, &it.UsersID, &it.ProductID, &it.Qty, &it.Name, &it.Price, &it.Stock); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// AddCartItem menambahkan produk ke cart; bila sudah ada, qty-nya diakumulasi.
func AddCartItem(ctx context.Context, usersID, productID int64, qty int) error {
	_, err := Db.ExecContext(ctx, `
		INSERT INTO cart (users_id, product_id, qty) VALUES ($1, $2, $3)
		ON CONFLICT (users_id, product_id) DO UPDATE SET qty = cart.qty + EXCLUDED.qty`,
		usersID, productID, qty,
	)
	return err
}

// SetCartQty menetapkan qty secara absolut untuk satu produk.
func SetCartQty(ctx context.Context, usersID, productID int64, qty int) error {
	res, err := Db.ExecContext(ctx,
		`UPDATE cart SET qty = $1 WHERE users_id = $2 AND product_id = $3`,
		qty, usersID, productID,
	)
	if err != nil {
		return err
	}
	return affectedOrNotFound(res)
}

func RemoveCartItem(ctx context.Context, usersID, productID int64) error {
	res, err := Db.ExecContext(ctx,
		`DELETE FROM cart WHERE users_id = $1 AND product_id = $2`,
		usersID, productID,
	)
	if err != nil {
		return err
	}
	return affectedOrNotFound(res)
}

// CountCartItems menghitung total qty (bukan jumlah baris) di cart.
func CountCartItems(ctx context.Context, usersID int64) (int, error) {
	var n int
	err := Db.QueryRowContext(ctx, `SELECT COALESCE(sum(qty), 0) FROM cart WHERE users_id = $1`, usersID).Scan(&n)
	return n, err
}

func ClearCart(ctx context.Context, usersID int64) error {
	_, err := Db.ExecContext(ctx, `DELETE FROM cart WHERE users_id = $1`, usersID)
	return err
}
