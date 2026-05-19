package data

import "github.com/jackc/pgx/v5/pgxpool"

type Models struct {
	Product ProductModel
}

func NewModels(db *pgxpool.Pool) *Models {
	return &Models{
		Product: ProductModel{db: db},
	}
}
