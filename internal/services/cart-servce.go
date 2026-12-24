package services

import (
	"rayaw-api/internal/models"
	"rayaw-api/internal/repositories"
)

type CartService struct {
	cartRepo    repositories.CartRepository
	productRepo repositories.ProductsRepository
}

func NewCartService(cartRepo repositories.CartRepository, productRepo repositories.ProductsRepository) *CartService {
	return &CartService{cartRepo: cartRepo, productRepo: productRepo}
}

func (cs *CartService) AddToCart(cartItem *models.CartItem) (int, error) {
	return cs.cartRepo.AddToCart(cartItem)
}

func (cs *CartService) RemoveFromCart(cartItemID int) error {
	return cs.cartRepo.RemoveFromCart(cartItemID)
}

func (cs *CartService) GetCartItemsByUserID(userID int) ([]*models.CartItemResponse, error) {

	productsId := []int{}

	//get cart items by user id
	cartItems, err := cs.cartRepo.GetCartItemsByUserID(userID)
	if err != nil {
		return nil, err
	}

	for _, cartItem := range cartItems {
		productsId = append(productsId, cartItem.ProductID)
	}

	products, err := cs.productRepo.GetProductsById(productsId)
	if err != nil {
		return nil, err
	}

	// Create response items
	var responseItems []*models.CartItemResponse

	for _, cartItem := range cartItems {
		for _, product := range *products {
			if cartItem.ProductID != product.Id {
				continue
			}
			responseItem := &models.CartItemResponse{
				ImageUrl:    product.Image_url,
				ProductName: product.Product_name,
				Price:       int(product.Price),
				Size:        cartItem.Size,
				Color:       cartItem.Color,
				Quantity:    cartItem.Quantity,
			}
			responseItems = append(responseItems, responseItem)
		}
	}
	return responseItems, nil
}

func (cs *CartService) UpdateQuantity(cartItemID int, newQuantity int) error {
	return cs.cartRepo.UpdateQuantity(cartItemID, newQuantity)
}
