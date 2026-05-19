package data

import "github.com/jackc/pgx/v5/pgxpool"

type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
	Category    string  `json:"category"`
	Rating      float64 `json:"rating"`
	ImageURL    string  `json:"image_url"`
}

type ProductModel struct {
	db *pgxpool.Pool
}

func (m *ProductModel) GetAllProducts() ([]Product, error) {
	return nil, nil
}
