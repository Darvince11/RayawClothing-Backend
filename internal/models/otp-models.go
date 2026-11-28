package models

import "time"

type OTP struct {
	Code     string
	Expire   time.Time
	UserId   int
	Verified bool
}

type OTPRequest struct {
	OtpCode string `json:"otp_code"`
	UserId  int    `json:"user_id"`
}

type ResendOtpRequest struct {
	Email string `json:"email"`
}
