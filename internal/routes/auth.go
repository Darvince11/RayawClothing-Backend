package routes

import (
	"net/http"
	"rayaw-api/internal/handlers"
)

type AuthRoutes struct {
	mux         *http.ServeMux
	authHandler *handlers.AuthenticationHandler
}

func NewAuthRoutes(mux *http.ServeMux, authHandler *handlers.AuthenticationHandler) *AuthRoutes {
	return &AuthRoutes{mux: mux, authHandler: authHandler}
}

func (a *AuthRoutes) RegisterRoutes() {
	a.mux.HandleFunc("POST /signup", a.authHandler.SignUpHandler)
	a.mux.HandleFunc("POST /login", a.authHandler.LoginHandler)
	a.mux.HandleFunc("POST /auth/refresh", a.authHandler.RefreshTokenHandler)
	a.mux.HandleFunc("PUT /auth/user/edit", a.authHandler.EditUserDetails)
	a.mux.HandleFunc("POST /auth/otp", a.authHandler.OtpHandler)
	a.mux.HandleFunc("PUT /auth/change-email", a.authHandler.ChangeEmailHandler)
	a.mux.HandleFunc("POST /auth/otp/resend", a.authHandler.ResendOtp)
	a.mux.HandleFunc("GET /auth/user/{id}", a.authHandler.GetUserHandler)
}
