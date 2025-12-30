package service

import (
	"github.com/twilio/twilio-go"
	openapi "github.com/twilio/twilio-go/rest/api/v2010"
	"log"
	"os"
	"smart-reply/model"
	"smart-reply/repository"
	"smart-reply/utils"
)

// OTPStore stores phone -> OTP temporarily (for dev/testing)
var OTPStore = make(map[string]string)

// SendOTP generates an OTP and sends via Twilio (or logs for dev)
func SendOTP(phone string) string {
	otp := utils.GenerateOTP()
	OTPStore[phone] = otp

	client := twilio.NewRestClientWithParams(twilio.ClientParams{
		Username: os.Getenv("TWILIO_ACCOUNT_SID"),
		Password: os.Getenv("TWILIO_AUTH_TOKEN"),
	})

	params := &openapi.CreateMessageParams{}
	params.SetTo(phone)
	params.SetFrom(os.Getenv("TWILIO_PHONE_NUMBER"))
	params.SetBody("Your OTP is: " + otp)

	log.Println("OTP for", phone, "is", otp)

	_, err := client.Api.CreateMessage(params)
	if err != nil {
		log.Println("Twilio error:", err.Error())
	}

	return otp
}

// VerifyOTP checks if OTP is correct for a phone number
func VerifyOTP(phone string, otp string) bool {
	if val, ok := OTPStore[phone]; ok && val == otp {
		delete(OTPStore, phone) // OTP used, delete
		return true
	}
	return false
}

// RegisterIfNotExists creates a user if phone number is new
func RegisterIfNotExists(phone string) (*model.User, error) {
	user, err := repository.GetUserByPhone(phone)
	if err != nil {
		user = &model.User{PhoneNumber: phone}
		repository.CreateUser(user)
	}
	return user, nil
}
