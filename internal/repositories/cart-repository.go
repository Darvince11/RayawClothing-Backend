package repositories

import (
	"database/sql"
	"rayaw-api/internal/models"
)

type CartRepository interface {
	AddToCart(cartItem *models.CartItem) (int, error)
	RemoveFromCart(cartItemID int) error
	GetCartItemsByUserID(userID int) ([]*models.CartItem, error)
	UpdateQuantity(cartItemID int, newQuantity int) error
}

type ImplCartRepository struct {
	db *sql.DB
}

func NewCartRepository(db *sql.DB) CartRepository {
	return &ImplCartRepository{db: db}
}

func (cr *ImplCartRepository) AddToCart(cartItem *models.CartItem) (int, error) {
	query := `INSERT INTO cart (user_id, product_id, quantity, size, color)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id`

	var id int

	err := cr.db.QueryRow(query, cartItem.UserID, cartItem.ProductID, cartItem.Quantity, cartItem.Size, cartItem.Color).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (cr *ImplCartRepository) RemoveFromCart(cartItemID int) error {
	query := `DELETE FROM cart WHERE id = $1`
	_, err := cr.db.Exec(query, cartItemID)
	return err
}

func (cr *ImplCartRepository) GetCartItemsByUserID(userID int) ([]*models.CartItem, error) {
	query := `SELECT id, user_id, product_id, quantity, size, color FROM cart WHERE user_id = $1`
	rows, err := cr.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cartItems []*models.CartItem
	for rows.Next() {
		var cartItem models.CartItem
		err := rows.Scan(&cartItem.ID, &cartItem.UserID, &cartItem.ProductID, &cartItem.Quantity, &cartItem.Size, &cartItem.Color)
		if err != nil {
			return nil, err
		}
		cartItems = append(cartItems, &cartItem)
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	return cartItems, nil
}

func (cr *ImplCartRepository) UpdateQuantity(cartItemID int, newQuantity int) error {
	query := `UPDATE cart SET quantity = $1 WHERE id = $2`
	_, err := cr.db.Exec(query, newQuantity, cartItemID)
	return err
}
