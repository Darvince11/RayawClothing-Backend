package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"rayaw-api/internal/models"
	"rayaw-api/internal/services"
	"rayaw-api/internal/services/email"
	"rayaw-api/utils"
	"strconv"
	"strings"
	"time"
)

type AuthenticationHandler struct {
	authService  *services.AuthService
	tokenService *services.TokenService
	emailService email.EmailService
	otpService   *services.OTPService
}

func NewAuthenticationHandler(
	authService *services.AuthService,
	tokenService *services.TokenService,
	emailService email.EmailService,
	otpService *services.OTPService,
) *AuthenticationHandler {
	return &AuthenticationHandler{authService: authService, tokenService: tokenService, emailService: emailService, otpService: otpService}
}

func (ah *AuthenticationHandler) SignUpHandler(w http.ResponseWriter, r *http.Request) {

	//extract the data
	var newUser models.SignUpRequest
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&newUser)
	if err != nil {
		fmt.Fprintf(w, "Error decoding body:%v", err)
		return
	}

	//Validate data
	if newUser.First_name == "" || newUser.Last_name == "" || newUser.Email == "" || newUser.User_password == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if newUser.Phone_number == "" || len(newUser.Phone_number) != 10 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	newUser.First_name = strings.ToLower(newUser.First_name)
	newUser.Last_name = strings.ToLower(newUser.Last_name)

	//sign up
	userId, err := ah.authService.Register(&newUser)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Error signing user up:%v", err)
		return
	}

	//generate otp
	fmt.Println("generating otp")
	otp, err := ah.otpService.GenerateOtp(userId)
	if err != nil {
		http.Error(w, fmt.Sprintf("%v", err), http.StatusInternalServerError)
	}
	// add otp
	err = ah.otpService.AddOtp(otp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	fmt.Println("added new otp: ", *otp)
	//send email
	emailMessage := models.EmailMessage{
		To:      newUser.Email,
		Subject: "Verify email for Rayaw Clothing",
		HTML: `<h3>OTP code</h3> </br>
		` + otp.Code,
	}

	err = ah.emailService.Send(context.Background(), &emailMessage)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	err = json.NewEncoder(w).Encode(map[string]int{"user_id": userId})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (ah *AuthenticationHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	//Handle login
	//extract the data
	type responseData struct {
		User_info     models.User `json:"user_info"`
		Access_token  string      `json:"access_token"`
		Refresh_token string      `json:"refresh_token"`
	}

	var userLoginRequest models.LoginRequest
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&userLoginRequest)
	if err != nil {
		fmt.Fprintf(w, "Error decoding body:%v", err)
	}

	//validate data
	if userLoginRequest.Email == "" || userLoginRequest.User_password == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	//login user
	user, err := ah.authService.Login(&userLoginRequest)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprintf(w, "Error loging user in:%v", err)
		return
	}
	// check if verified
	if !user.Verified {
		http.Error(w, "user not verified", http.StatusUnauthorized)
		return
	}

	//generate tokens
	accessToken, err := ah.tokenService.GenerateAccesToken("customer", time.Duration(utils.AccessTokenExpiry))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintln(w, "Error generating access token:", err)
		return
	}

	//generate refresh token
	exp := time.Now().Add(time.Duration(utils.RefreshTokenExpiry) * time.Second)
	refreshToken, err := ah.tokenService.GenerateRefreshToken(user.Id, exp)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintln(w, "Error generating refresh token:", err)
		return
	}

	err = ah.tokenService.UpdateRefreshTokenByUserId(user.Id, refreshToken)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintln(w, "Error updating refresh token: ", err)
		return
	}

	//return response
	res := models.Response[responseData]{
		Success: true,
		Data: responseData{
			User_info:     *user,
			Access_token:  accessToken,
			Refresh_token: refreshToken.Token,
		},
		Message: "user loged in successfully",
		Error:   map[string]any{},
		Meta:    map[string]any{},
	}
	encoder := json.NewEncoder(w)
	if err := encoder.Encode(res); err != nil {
		fmt.Println("Error encoding data:", err)
		return
	}
}

func (ah *AuthenticationHandler) RefreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	var refreshTokenRequest models.RefreshTokenRequest
	err := json.NewDecoder(r.Body).Decode(&refreshTokenRequest)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Error decoding body:%v", err)
		return
	}

	//get refresh token
	refreshToken, err := ah.tokenService.GetRefreshToken(refreshTokenRequest.RefreshToken)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprintf(w, "Error getting refresh token:%v", err)
		return
	}

	// check if refresh token is expired
	if time.Now().After(refreshToken.Expiry) {
		err := ah.tokenService.RevokeRefreshToken(refreshToken.Token)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, "Error revoking refresh token:%v", err)
			return
		}
		fmt.Println("Token has been revoked")
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprintf(w, "Refresh token is expired")
		return
	}

	exp := time.Until(time.Now().Add(time.Minute))
	accessToken, err := ah.tokenService.GenerateAccesToken("user", exp)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "Error generating access token:%v", err)
		return
	}

	//response
	response := models.Response[models.TokenResponse]{
		Success: true,
		Data: models.TokenResponse{
			AccessToken: accessToken,
		},
		Message: "Access token successfuly regenerated",
	}

	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "Error encoding response: ", err)
		return
	}
}

func (ah *AuthenticationHandler) EditUserDetails(w http.ResponseWriter, r *http.Request) {
	userIdStr := r.PathValue("id")
	if userIdStr == "" {
		http.Error(w, "Missing user ID", http.StatusBadRequest)
		return
	}

	userId, err := strconv.Atoi(userIdStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var editDetails models.EditUserRequest
	err = json.NewDecoder(r.Body).Decode(&editDetails)

	if err != nil {
		http.Error(w, fmt.Sprintf("Error decoding json: %v", err), http.StatusInternalServerError)
	}

	if editDetails.Email == "" {
		http.Error(w, "email was not provided", http.StatusBadRequest)
	}

	user, err := ah.authService.GetUserById(userId)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error getting user: %v", err), http.StatusInternalServerError)
	}

	var newUser models.User

	if editDetails.First_name != "" {
		newUser.First_name = editDetails.First_name
	} else {
		newUser.First_name = user.First_name
	}
	if editDetails.Last_name != "" {
		newUser.Last_name = editDetails.Last_name
	} else {
		newUser.Last_name = user.Last_name
	}
	if editDetails.Phone_number != "" {
		newUser.Phone_number = editDetails.Phone_number
	} else {
		newUser.Phone_number = user.Phone_number
	}

	newUser.Email = user.Email
	newUser.User_password = user.User_password

	err = ah.authService.UpadateUser(user.Id, &newUser)

	if err != nil {
		http.Error(w, fmt.Sprintf("Error updating user: %v", err), http.StatusInternalServerError)
	}

	w.WriteHeader(http.StatusAccepted)
}

func (ah *AuthenticationHandler) OtpHandler(w http.ResponseWriter, r *http.Request) {
	var otpRequest models.OTPRequest
	type responseData struct {
		User_info     models.User `json:"user_info"`
		Access_token  string      `json:"access_token"`
		Refresh_token string      `json:"refresh_token"`
	}

	err := json.NewDecoder(r.Body).Decode(&otpRequest)
	if err != nil {
		http.Error(w, fmt.Sprintf("error decoding json: %v", err), http.StatusInternalServerError)
		return
	}

	// verify otp
	err = ah.otpService.ValidateOtp(otpRequest.OtpCode)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	//on error send error code
	user, err := ah.authService.GetUserById(otpRequest.UserId)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintln(w, "Error getting user:", err)
		return
	}

	//update user verified
	user.Verified = true
	err = ah.authService.UpadateUser(user.Id, user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	//on success return generate tokens and json response
	accessToken, err := ah.tokenService.GenerateAccesToken("customer", time.Duration(utils.AccessTokenExpiry))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintln(w, "Error generating access token:", err)
		return
	}
	refreshToken, err := ah.tokenService.GenerateRefreshToken(user.Id, time.Now().Add(time.Duration(utils.RefreshTokenExpiry)*time.Second))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintln(w, "Error generating referesh token:", err)
		return
	}

	err = ah.tokenService.StoreRefreshToken(refreshToken)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintln(w, "Error storing refresh token:", err)
		return
	}

	//response
	res := models.Response[responseData]{
		Success: true,
		Data: responseData{
			User_info:     *user,
			Access_token:  accessToken,
			Refresh_token: refreshToken.Token,
		},
		Message: "user signup in successfully",
		Error:   map[string]any{},
		Meta:    map[string]any{},
	}
	encoder := json.NewEncoder(w)
	if err := encoder.Encode(res); err != nil {
		fmt.Println("Error encoding data:", err)
		return
	}
}

func (ah *AuthenticationHandler) ChangeEmailHandler(w http.ResponseWriter, r *http.Request) {
	var changeEmialRequest models.ChangeEmailRequest

	err := json.NewDecoder(r.Body).Decode(&changeEmialRequest)
	if err != nil {
		http.Error(w, fmt.Sprintf("error decoding json: %v", err), http.StatusInternalServerError)
	}

	user, err := ah.authService.GetUserById(changeEmialRequest.UserId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	user.Email = changeEmialRequest.Email

	err = ah.authService.UpadateUser(changeEmialRequest.UserId, user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	//generate otp
	otp, err := ah.otpService.GenerateOtp(user.Id)
	if err != nil {
		http.Error(w, fmt.Sprintf("%v", err), http.StatusInternalServerError)
	}
	// add otp
	err = ah.otpService.AddOtp(otp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	//send email
	emailMessage := models.EmailMessage{
		To:      changeEmialRequest.Email,
		Subject: "Verify email for Rayaw Clothing",
		HTML: `<h3>OTP code</h3> </br>
		` + otp.Code,
	}

	err = ah.emailService.Send(context.Background(), &emailMessage)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	err = json.NewEncoder(w).Encode(map[string]int{"user_id": user.Id})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (ah *AuthenticationHandler) ResendOtp(w http.ResponseWriter, r *http.Request) {
	var resendOtpRequest models.ResendOtpRequest
	err := json.NewDecoder(r.Body).Decode(&resendOtpRequest)
	if err != nil {
		http.Error(w, fmt.Sprintf("error decoding json: %v", err), http.StatusInternalServerError)
	}

	user, err := ah.authService.GetUserByEmail(resendOtpRequest.Email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	//generate otp
	otp, err := ah.otpService.GenerateOtp(user.Id)
	if err != nil {
		http.Error(w, fmt.Sprintf("%v", err), http.StatusInternalServerError)
	}
	// add otp
	err = ah.otpService.AddOtp(otp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	//send email
	emailMessage := models.EmailMessage{
		To:      user.Email,
		Subject: "Verify email for Rayaw Clothing",
		HTML: `<h3>OTP code</h3> </br>
		` + otp.Code,
	}

	err = ah.emailService.Send(context.Background(), &emailMessage)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	err = json.NewEncoder(w).Encode(map[string]int{"user_id": user.Id})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (ah *AuthenticationHandler) GetUserHandler(w http.ResponseWriter, r *http.Request) {
	userIdParam := r.PathValue("id")
	if userIdParam == "" {
		http.Error(w, "user id missing", http.StatusBadRequest)
		return
	}
	userId, err := strconv.Atoi(userIdParam)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	user, err := ah.authService.GetUserById(userId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	res := models.Response[models.User]{
		Success: true,
		Message: "successful",
		Data:    *user,
	}

	if err := json.NewEncoder(w).Encode(res); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

}
