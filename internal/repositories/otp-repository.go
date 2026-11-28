package repositories

import (
	"database/sql"
	"rayaw-api/internal/models"
)

type OTPRepository interface {
	AddOTP(otp *models.OTP) error
	UpdateOTP(otp string, verified bool) error
	GetOtp(otpCode string) (*models.OTP, error)
}

type ImplOTPRepository struct {
	db *sql.DB
}

func NewOTPRepository(db *sql.DB) OTPRepository {
	return &ImplOTPRepository{db: db}
}

func (or *ImplOTPRepository) AddOTP(otp *models.OTP) error {
	query := `INSERT INTO otp (code, expire, user_id, verified) VALUES
	($1, $2, $3, $4)	
	`
	_, err := or.db.Exec(query, otp.Code, otp.Expire, otp.UserId, otp.Verified)
	if err != nil {
		return err
	}
	return nil
}

func (or *ImplOTPRepository) UpdateOTP(otp string, verified bool) error {
	query := `UPDATE otp 
	SET verified=$1
	WHERE code=$2;
	`
	_, err := or.db.Exec(query, verified, otp)

	if err != nil {
		return err
	}

	return nil
}

func (or *ImplOTPRepository) GetOtp(otpCode string) (*models.OTP, error) {
	query := `SELECT code, expire, user_id, verified FROM otp
	WHERE code=$1;
	`
	var otp models.OTP
	err := or.db.QueryRow(query, otpCode).Scan(&otp.Code, &otp.Expire, &otp.UserId, &otp.Verified)
	if err != nil {
		return nil, err
	}
	return &otp, nil
}
