package repositories

import (
	"rayaw-api/internal/models"
	"rayaw-api/internal/tests"
	"testing"
)

func TestCartRepository(t *testing.T) {
	db := tests.SetupTestDB(t)
	if db == nil {
		t.Fatal("db is nil")
	}
	repo := NewCartRepository(db)

	cartItem := models.CartItem{
		UserID:    19,
		ProductID: 1,
		Quantity:  2,
		Size:      "M",
		Color:     "Red",
	}

	// test addtocart
	cartId, err := repo.AddToCart(&cartItem)
	if err != nil {
		t.Fatalf("Error adding to cart: %v", err)
	}
	if cartId == 0 {
		t.Fatal("Expected non-zero cart ID")
	}

	t.Logf("Added to cart with ID: %d", cartId)

	// test getcartitemsbyuserid
	cartItems, err := repo.GetCartItemsByUserID(cartItem.UserID)
	if err != nil {
		t.Fatalf("Error getting cart items: %v", err)
	}
	if len(cartItems) == 0 {
		t.Fatal("Expected non-empty cart items")
	}
	t.Logf("Retrieved cart items for user %d", cartItem.UserID)

	// test update quantity
	err = repo.UpdateQuantity(cartId, 5)
	if err != nil {
		t.Fatalf("Error updating quantity: %v", err)
	}

}
