package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type urlRep struct {
	db *pgxpool.Pool
}

func NewUrlRep(db *pgxpool.Pool) *urlRep {



	return &urlRep{db: db}
}

func (r *urlRep) Create (ctx context.Context, shortCode string, originalUrl string) (int64, error) {
	var id int64
	query := `
INSERT INTO Url (OriginalUrl, ShortCode) 
VALUES ($1, $2)
RETURNING id
`
	err := r.db.QueryRow(ctx, query, originalUrl, shortCode).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("Failed to create Url: %w", err)
	}
	return id, nil
}
