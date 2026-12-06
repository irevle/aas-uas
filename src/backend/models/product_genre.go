package models

import "context"

// ProductGenre merepresentasikan tabel pivot product_has_genre (PK gabungan).
type ProductGenre struct {
	ProductID int64 `json:"product_id"`
	GenreID   int64 `json:"genre_id"`
}

// AddProductGenre menautkan genre ke produk; idempoten berkat ON CONFLICT DO NOTHING.
func AddProductGenre(ctx context.Context, productID, genreID int64) error {
	_, err := Db.ExecContext(ctx,
		`INSERT INTO product_has_genre (product_id, genre_id) VALUES ($1, $2)
		 ON CONFLICT (product_id, genre_id) DO NOTHING`,
		productID, genreID,
	)
	return err
}

func RemoveProductGenre(ctx context.Context, productID, genreID int64) error {
	res, err := Db.ExecContext(ctx,
		`DELETE FROM product_has_genre WHERE product_id = $1 AND genre_id = $2`,
		productID, genreID,
	)
	if err != nil {
		return err
	}
	return affectedOrNotFound(res)
}

func ListGenresByProduct(ctx context.Context, productID int64) ([]Genre, error) {
	rows, err := Db.QueryContext(ctx, `
		SELECT g.id, g.genre
		FROM product_has_genre phg
		JOIN genre g ON g.id = phg.genre_id
		WHERE phg.product_id = $1
		ORDER BY g.id`, productID)
	if err != nil {
		return nil, err
	}
	return scanGenres(rows)
}

func ListProductsByGenre(ctx context.Context, genreID int64) ([]Product, error) {
	rows, err := Db.QueryContext(ctx, `
		SELECT p.id, p.name, p.stock, p.price, p.rating, p.thumbnail, p.description, p.author
		FROM product_has_genre phg
		JOIN product p ON p.id = phg.product_id
		WHERE phg.genre_id = $1
		ORDER BY p.id`, genreID)
	if err != nil {
		return nil, err
	}
	return scanProducts(rows)
}
