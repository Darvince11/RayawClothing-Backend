package routes

import (
	"net/http"
	"rayaw-api/internal/handlers"
)

type CartRoutes struct {
	mux         *http.ServeMux
	cartHandler *handlers.CartHandler
}

func NewCartRoutes(mux *http.ServeMux, cartHandler *handlers.CartHandler) *CartRoutes {
	return &CartRoutes{mux: mux, cartHandler: cartHandler}
}

func (c *CartRoutes) RegisterRoutes() {
	c.mux.HandleFunc("POST /cart", c.cartHandler.AddToCartHandler)
	c.mux.HandleFunc("DELETE /cart/{id}", c.cartHandler.RemoveFromCartHandler)
	c.mux.HandleFunc("GET /cart/{userId}", c.cartHandler.GetCartItemsByUserIDHandler)
	c.mux.HandleFunc("PUT /cart/{id}", c.cartHandler.UpdateQuantityHandler)
}
