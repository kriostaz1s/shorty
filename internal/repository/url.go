package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type urlRep struct {
	db *pgxpool.Pool
}

func NewUrlRep(db *pgxpool.Pool) *urlRep {

	return &urlRep{db: db}
}

func (r *urlRep) Create(ctx context.Context, originalUrl string, shortCode string) (int64, error) {
	var id int64
	query := `
INSERT INTO urls (original_url,short_code) 
VALUES ($1, $2)
RETURNING id
`
	err := r.db.QueryRow(ctx, query, originalUrl, shortCode).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("Failed to create Url: %w", err)
	}
	return id, nil
}
func (r *urlRep) GetByShortCode(ctx context.Context, shortCode string) (originalUrl string, err error) {
	query := `
	select original_url from urls where short_code = $1
`
	err = r.db.QueryRow(ctx, query, shortCode).Scan(&originalUrl)
	if err != nil {
		if err == pgx.ErrNoRows {
			return "", fmt.Errorf("Failed to found originalUrl: %w", err)
		} else {
			return "", fmt.Errorf("Failed to get originalUrl: %w", err)
		}
	}
	return originalUrl, nil
}
