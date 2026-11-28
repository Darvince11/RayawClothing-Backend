package repositories

import (
	"rayaw-api/internal/models"
	"rayaw-api/internal/tests"
	"testing"
	"time"
)

func TestOtpRepository(t *testing.T) {
	db := tests.SetupTestDB(t)
	if db == nil {
		t.Fatal("db is nil")
	}

	otpRepo := NewOTPRepository(db)

	//test add otp
	otp := models.OTP{
		Code:     "223346",
		Expire:   time.Now().Add(5 * time.Second),
		UserId:   1,
		Verified: false,
	}

	err := otpRepo.AddOTP(&otp)
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	//test update verified
	err = otpRepo.UpdateOTP(otp.Code, true)
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	//test get otp

	fetchedOtp, err := otpRepo.GetOtp("123346")
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	} else {
		t.Logf("Otp fectched succesfuly: %v", fetchedOtp)
	}

}
