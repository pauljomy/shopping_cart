package data

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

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

func (m *ProductModel) GetAllProducts(baseURL string) ([]Product, error) {
	rows, err := m.db.Query(context.Background(),
		`SELECT id, name, description, price, quantity, category, rating FROM products`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Quantity, &p.Category, &p.Rating)
		if err != nil {
			return nil, err
		}
		p.ImageURL = fmt.Sprintf("%s/v1/products/%d/image", baseURL, p.ID)
		products = append(products, p)
	}
	return products, rows.Err()
}

func (m *ProductModel) GetImage(id int) ([]byte, string, error) {
	var imageData []byte
	var imageType string
	err := m.db.QueryRow(context.Background(),
		`SELECT image_data, image_type FROM products WHERE id = $1`, id).
		Scan(&imageData, &imageType)
	if err != nil {
		return nil, "", err
	}
	return imageData, imageType, nil
}
