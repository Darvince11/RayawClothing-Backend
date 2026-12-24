package routes

import (
	"database/sql"
	"net/http"
	"rayaw-api/internal/config"
	"rayaw-api/internal/handlers"
	"rayaw-api/internal/middleware"
	"rayaw-api/internal/repositories"
	"rayaw-api/internal/services"
	"rayaw-api/internal/services/email"
)

func ServerMux(config *config.Config, db *sql.DB, client *http.Client) http.Handler {
	mux := http.NewServeMux()

	//Handle email service
	apiKey := config.ResendApiKey
	from := config.EmailFrom
	emailClient, err := email.NewResendService(apiKey, from)
	if err != nil {
		panic(err)
	}

	otpRepo := repositories.NewOTPRepository(db)
	otpService := services.NewOTPService(otpRepo)

	//Handle auth
	tokenRepo := repositories.NewTokenRepository(db)
	tokenService := services.NewTokenService(config.AuthConfig.JWTSecretKey, tokenRepo)
	authRepo := repositories.NewAuthRepository(db)
	authService := services.NewAuthService(authRepo)
	authHandlers := handlers.NewAuthenticationHandler(authService, tokenService, emailClient, otpService)
	authRoutes := NewAuthRoutes(mux, authHandlers)
	authRoutes.RegisterRoutes()

	//Handle products
	productRepo := repositories.NewProductsRepository(db)
	productService := services.NewProductService(productRepo)
	productHandlers := handlers.NewProductsHandler(productService)
	productRoutes := NewProductsRoutes(mux, productHandlers)
	productRoutes.RegisterRoutes()

	//Handle payments
	paymentRepo := repositories.NewImplPaymentRepository(db)
	paymentService := services.NewPaymentService(paymentRepo, config, client)
	paymentHandler := handlers.NewPaymentHandler(paymentService, config)
	paymentRoutes := NewPaymentRoutes(mux, paymentHandler)
	paymentRoutes.RegisterRoutes()

	//Handle orders
	orderRepo := repositories.NewOrderRepository(db)
	orderService := services.NewOrderService(orderRepo, productRepo, db, paymentService)
	orderHandler := handlers.NewOrderHandler(orderService)
	orderRoutes := NewOrderRoutes(mux, orderHandler)
	orderRoutes.RegisterRoutes()

	//set payment service with order service
	paymentHandler.SetPaymentService(orderService)

	//Handle cart
	cartRepo := repositories.NewCartRepository(db)
	cartService := services.NewCartService(cartRepo, productRepo)
	cartHandler := handlers.NewCartHandler(cartService)
	cartRoutes := NewCartRoutes(mux, cartHandler)
	cartRoutes.RegisterRoutes()

	return middleware.CorsMiddleware(middleware.AuthenticationMiddleware(middleware.LoggerMiddleware(mux), tokenService))
}
