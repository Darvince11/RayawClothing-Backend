package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"rayaw-api/internal/models"
	"rayaw-api/internal/services"
	"strconv"
)

type CartHandler struct {
	cs *services.CartService
}

func NewCartHandler(cs *services.CartService) *CartHandler {
	return &CartHandler{cs: cs}
}

func (ch *CartHandler) AddToCartHandler(w http.ResponseWriter, r *http.Request) {
	var cartItem models.CartItem

	err := json.NewDecoder(r.Body).Decode(&cartItem)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, err := ch.cs.AddToCart(&cartItem)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := struct {
		Message string `json:"message"`
		CartId  int    `json:"cart_id"`
	}{Message: "Item added to cart successfully", CartId: id}
	w.WriteHeader(http.StatusAccepted)

	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

}

func (ch *CartHandler) RemoveFromCartHandler(w http.ResponseWriter, r *http.Request) {
	cartId := r.PathValue("id")

	if cartId == "" {
		http.Error(w, "Missing cart item ID", http.StatusBadRequest)
		return
	}
	cartItemId, err := strconv.Atoi(cartId)
	if err != nil {
		http.Error(w, "Invalid cart item ID", http.StatusBadRequest)
		return
	}

	err = ch.cs.RemoveFromCart(cartItemId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	fmt.Fprint(w, "Item removed from cart successfully")
}

func (ch *CartHandler) GetCartItemsByUserIDHandler(w http.ResponseWriter, r *http.Request) {
	userIdStr := r.PathValue("userId")
	if userIdStr == "" {
		http.Error(w, "Missing user ID", http.StatusBadRequest)
		return
	}
	userId, err := strconv.Atoi(userIdStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}
	cartItems, err := ch.cs.GetCartItemsByUserID(userId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = json.NewEncoder(w).Encode(cartItems)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (ch *CartHandler) UpdateQuantityHandler(w http.ResponseWriter, r *http.Request) {
	cartIdStr := r.PathValue("id")
	var newQuantity struct {
		NewQuantity int `json:"new_quantity"`
	}

	err := json.NewDecoder(r.Body).Decode(&newQuantity)
	if err != nil {
		http.Error(w, "Invalid JSON in request body", http.StatusBadRequest)
		return
	}

	if cartIdStr == "" || newQuantity.NewQuantity == 0 {
		http.Error(w, "Missing required parameters", http.StatusBadRequest)
		return
	}

	cartId, err := strconv.Atoi(cartIdStr)
	if err != nil {
		http.Error(w, "Invalid cart item ID", http.StatusBadRequest)
		return
	}

	err = ch.cs.UpdateQuantity(cartId, newQuantity.NewQuantity)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	fmt.Fprint(w, "Quantity updated successfully")
}
