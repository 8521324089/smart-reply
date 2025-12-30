package controller

import (
	"log"
	"net/http"
	"smart-reply/model"
	"smart-reply/repository"
	"smart-reply/service"
	"smart-reply/utils"

	"github.com/gin-gonic/gin"
)

type LoginRequest struct {
	Phone string `json:"phone" binding:"required"`
}

type VerifyOTPRequest struct {
	Phone string `json:"phone" binding:"required"`
	OTP   string `json:"otp" binding:"required"`
}

// STEP 1: Send OTP
func Login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Println("📞 Login request for phone:", req.Phone)

	service.SendOTP(req.Phone)

	c.JSON(http.StatusOK, gin.H{
		"status": "otp sent",
	})
}

// STEP 2: Verify OTP & issue JWT
func VerifyOTP(c *gin.Context) {
	var req VerifyOTPRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Println("🔐 Verifying OTP for phone:", req.Phone)

	if service.VerifyOTP(req.Phone, req.OTP) {
		token, err := utils.GenerateToken(req.Phone)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "token generation failed"})
			return
		}

		// ensure user exists in database (create on first verify)
		if _, err := repository.GetUserByPhone(req.Phone); err != nil {
			// create a minimal user record
			_ = repository.CreateUser(&model.User{PhoneNumber: req.Phone})
		}

		c.JSON(http.StatusOK, gin.H{
			"token": token,
		})
		return
	}

	c.JSON(http.StatusUnauthorized, gin.H{
		"error": "invalid otp",
	})
}
