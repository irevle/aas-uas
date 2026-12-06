package models

import (
	"context"
	"database/sql"
	"errors"
)

type Review struct {
	ID        int64    `json:"id"`
	UsersID   int64    `json:"users_id"`
	ProductID int64    `json:"product_id"`
	Rating    *float32 `json:"rating"`
	Comment   *string  `json:"comment"`
}

const reviewSelect = `
	SELECT id, users_id, product_id, rating, comment
	FROM review`

func scanReview(row *sql.Row) (*Review, error) {
	var rv Review
	err := row.Scan(&rv.ID, &rv.UsersID, &rv.ProductID, &rv.Rating, &rv.Comment)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &rv, nil
}

func scanReviews(rows *sql.Rows) ([]Review, error) {
	defer rows.Close()
	var out []Review
	for rows.Next() {
		var rv Review
		if err := rows.Scan(&rv.ID, &rv.UsersID, &rv.ProductID, &rv.Rating, &rv.Comment); err != nil {
			return nil, err
		}
		out = append(out, rv)
	}
	return out, rows.Err()
}

func GetReviewByID(ctx context.Context, id int64) (*Review, error) {
	return scanReview(Db.QueryRowContext(ctx, reviewSelect+` WHERE id = $1`, id))
}

func ListReviewsByProduct(ctx context.Context, productID int64, limit, offset int) ([]Review, error) {
	rows, err := Db.QueryContext(ctx,
		reviewSelect+` WHERE product_id = $1 ORDER BY id LIMIT $2 OFFSET $3`,
		productID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	return scanReviews(rows)
}

func ListReviews(ctx context.Context, limit, offset int) ([]Review, error) {
	rows, err := Db.QueryContext(ctx, reviewSelect+` ORDER BY id LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	return scanReviews(rows)
}

func CreateReview(ctx context.Context, rv Review) (int64, error) {
	var id int64
	err := Db.QueryRowContext(ctx,
		`INSERT INTO review (users_id, product_id, rating, comment)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		rv.UsersID, rv.ProductID, rv.Rating, rv.Comment,
	).Scan(&id)
	return id, err
}

func UpdateReview(ctx context.Context, rv Review) error {
	res, err := Db.ExecContext(ctx,
		`UPDATE review SET rating = $1, comment = $2 WHERE id = $3`,
		rv.Rating, rv.Comment, rv.ID,
	)
	if err != nil {
		return err
	}
	return affectedOrNotFound(res)
}

func DeleteReview(ctx context.Context, id int64) error {
	res, err := Db.ExecContext(ctx, `DELETE FROM review WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return affectedOrNotFound(res)
}
