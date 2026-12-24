package models

import "time"

type CartItem struct {
	ID        uint      `json:"id"`
	UserID    int       `json:"user_id"`
	ProductID int       `json:"product_id"`
	Quantity  int       `json:"quantity"`
	Size      string    `json:"size"`
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"created_at"`
}

type CartItemResponse struct {
	ImageUrl    string `json:"image_url"`
	ProductName string `json:"product_name"`
	Price       int    `json:"price"`
	Size        string `json:"size"`
	Color       string `json:"color"`
	Quantity    int    `json:"quantity"`
}
