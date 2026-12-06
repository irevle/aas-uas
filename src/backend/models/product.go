package models

import (
	"context"
	"database/sql"
	"errors"
)

type Product struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Stock       int     `json:"stock"`
	Price       int64   `json:"price"`
	Rating      float32 `json:"rating"`
	Thumbnail   *string `json:"thumbnail"`
	Description *string `json:"description"`
	Author      *string `json:"author"`
}

const productSelect = `
	SELECT id, name, stock, price, rating, thumbnail, description, author
	FROM product`

func scanProduct(row *sql.Row) (*Product, error) {
	var p Product
	err := row.Scan(&p.ID, &p.Name, &p.Stock, &p.Price, &p.Rating, &p.Thumbnail, &p.Description, &p.Author)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func scanProducts(rows *sql.Rows) ([]Product, error) {
	defer rows.Close()
	var out []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Stock, &p.Price, &p.Rating, &p.Thumbnail, &p.Description, &p.Author); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func GetProductByID(ctx context.Context, id int64) (*Product, error) {
	return scanProduct(Db.QueryRowContext(ctx, productSelect+` WHERE id = $1`, id))
}

func ListProducts(ctx context.Context, limit, offset int) ([]Product, error) {
	rows, err := Db.QueryContext(ctx, productSelect+` ORDER BY id LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	return scanProducts(rows)
}

// FilterProducts mencari produk berdasarkan kata kunci (nama/author) dan genre opsional.
// genreID 0 berarti semua genre; q kosong berarti semua produk.
func FilterProducts(ctx context.Context, q string, genreID, limit, offset int64) ([]Product, error) {
	rows, err := Db.QueryContext(ctx, `
		SELECT DISTINCT p.id, p.name, p.stock, p.price, p.rating, p.thumbnail, p.description, p.author
		FROM product p
		LEFT JOIN product_has_genre phg ON phg.product_id = p.id
		WHERE ($1 = '' OR p.name ILIKE '%' || $1 || '%' OR COALESCE(p.author, '') ILIKE '%' || $1 || '%')
		  AND ($2 = 0 OR phg.genre_id = $2)
		ORDER BY p.id
		LIMIT $3 OFFSET $4`, q, genreID, limit, offset)
	if err != nil {
		return nil, err
	}
	return scanProducts(rows)
}

// ProductWithGenres membawa daftar nama genre untuk kebutuhan halaman katalog.
type ProductWithGenres struct {
	Product
	Genres []string `json:"genres"`
}

// ListProductsWithGenres mengambil produk beserta genre-nya, dengan filter kata kunci
// (nama/author) dan nama genre opsional. String kosong berarti tanpa filter.
func ListProductsWithGenres(ctx context.Context, q, genre string) ([]ProductWithGenres, error) {
	rows, err := Db.QueryContext(ctx, `
		SELECT p.id, p.name, p.stock, p.price, p.rating, p.thumbnail, p.description, p.author, g.genre
		FROM product p
		LEFT JOIN product_has_genre phg ON phg.product_id = p.id
		LEFT JOIN genre g ON g.id = phg.genre_id
		WHERE ($1 = '' OR p.name ILIKE '%' || $1 || '%' OR COALESCE(p.author, '') ILIKE '%' || $1 || '%')
		  AND ($2 = '' OR EXISTS (
		      SELECT 1 FROM product_has_genre phg2
		      JOIN genre g2 ON g2.id = phg2.genre_id
		      WHERE phg2.product_id = p.id AND g2.genre = $2
		  ))
		ORDER BY p.id, g.genre`, q, genre)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ProductWithGenres
	var cur *ProductWithGenres
	for rows.Next() {
		var p Product
		var genreName *string
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Stock, &p.Price, &p.Rating,
			&p.Thumbnail, &p.Description, &p.Author, &genreName,
		); err != nil {
			return nil, err
		}
		if cur == nil || cur.ID != p.ID {
			out = append(out, ProductWithGenres{Product: p})
			cur = &out[len(out)-1]
		}
		if genreName != nil {
			cur.Genres = append(cur.Genres, *genreName)
		}
	}
	return out, rows.Err()
}

func CountProducts(ctx context.Context) (int64, error) {
	var n int64
	err := Db.QueryRowContext(ctx, `SELECT count(*) FROM product`).Scan(&n)
	return n, err
}

func CreateProduct(ctx context.Context, p Product) (int64, error) {
	var id int64
	err := Db.QueryRowContext(ctx,
		`INSERT INTO product (name, stock, price, rating, thumbnail, description, author)
		 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		p.Name, p.Stock, p.Price, p.Rating, p.Thumbnail, p.Description, p.Author,
	).Scan(&id)
	return id, err
}

func UpdateProduct(ctx context.Context, p Product) error {
	res, err := Db.ExecContext(ctx,
		`UPDATE product
		 SET name = $1, stock = $2, price = $3, rating = $4, thumbnail = $5, description = $6, author = $7
		 WHERE id = $8`,
		p.Name, p.Stock, p.Price, p.Rating, p.Thumbnail, p.Description, p.Author, p.ID,
	)
	if err != nil {
		return err
	}
	return affectedOrNotFound(res)
}

// AdjustProductStock menambah/mengurangi stok dan mengembalikan stok terbaru.
// Perubahan yang membuat stok negatif ditolak dengan ErrInsufficientStock.
func AdjustProductStock(ctx context.Context, id int64, delta int) (int, error) {
	var stock int
	err := Db.QueryRowContext(ctx,
		`UPDATE product SET stock = stock + $1 WHERE id = $2 AND stock + $1 >= 0 RETURNING stock`,
		delta, id,
	).Scan(&stock)
	if errors.Is(err, sql.ErrNoRows) {
		if _, getErr := GetProductByID(ctx, id); getErr != nil {
			return 0, getErr
		}
		return 0, ErrInsufficientStock
	}
	if err != nil {
		return 0, err
	}
	return stock, nil
}

func DeleteProduct(ctx context.Context, id int64) error {
	res, err := Db.ExecContext(ctx, `DELETE FROM product WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return affectedOrNotFound(res)
}
