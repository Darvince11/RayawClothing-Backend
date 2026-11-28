package services

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"rayaw-api/internal/models"
	"rayaw-api/internal/repositories"
	"time"
)

type OTPService struct {
	or repositories.OTPRepository
}

func NewOTPService(or repositories.OTPRepository) *OTPService {
	return &OTPService{or: or}
}

func (os *OTPService) AddOtp(otp *models.OTP) error {
	return os.or.AddOTP(otp)
}

func (os *OTPService) UpdateOtp(otp string, verified bool) error {
	return os.or.UpdateOTP(otp, verified)
}

func (os *OTPService) GenerateOtp(userId int) (*models.OTP, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return nil, err
	}

	code := fmt.Sprintf("%06d", n.Int64())
	otp := models.OTP{
		Code:     code,
		Expire:   time.Now().Add(5 * time.Minute),
		UserId:   userId,
		Verified: false,
	}
	return &otp, nil
}

func (os *OTPService) ValidateOtp(otpCode string) error {
	otp, err := os.or.GetOtp(otpCode)

	if err != nil {
		return err
	}

	isExpired := time.Now().After(otp.Expire)

	if isExpired {
		return errors.New("otp expired")
	}

	err = os.or.UpdateOTP(otpCode, true)
	if err != nil {
		return err
	}

	return nil
}
