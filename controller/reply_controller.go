package controller

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"smart-reply/model"
	"smart-reply/repository"
	"smart-reply/service"
)

type GenerateReplyRequest struct {
	ContactNumber string `json:"contactNumber"`
	Message       string `json:"message"`
}

func GenerateReply(c *gin.Context) {
	var req GenerateReplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	phone := c.GetString("phone")
	user, err := repository.GetUserByPhone(phone)
	if err != nil {
		// create user on the fly if not present
		newUser := model.User{PhoneNumber: phone}
		if err := repository.CreateUser(&newUser); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
			return
		}
		user = &newUser
	}

	// fetch last 50 messages for this contact; if DB fetch fails we log and continue
	history, err := repository.GetRecentMessages(user.ID, req.ContactNumber, 50)
	if err != nil {
		log.Printf("warning: failed to fetch message history for user %d contact %s: %v", user.ID, req.ContactNumber, err)
		// proceed with empty history so GPT can still generate based on current message
		history = []model.Message{}
	}

	// If there is no conversation history and no incoming message, return initiative prompts
	if len(history) == 0 && req.Message == "" {
		c.JSON(http.StatusOK, gin.H{
			"replies": []string{"Hi", "Hello", "Hey there!"},
		})
		return
	}

	replies := service.GenerateReplies(history, req.Message)

	c.JSON(http.StatusOK, gin.H{
		"replies": replies,
	})
}

type StoreMessageRequest struct {
	ContactNumber string `json:"contactNumber"`
	Message       string `json:"message"`
	Direction     string `json:"direction"` // "IN" or "OUT"
}

func StoreMessage(c *gin.Context) {
	var req StoreMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	if req.Direction != "IN" && req.Direction != "OUT" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid direction"})
		return
	}

	phone := c.GetString("phone")
	user, err := repository.GetUserByPhone(phone)
	if err != nil {
		// create the user if not found so messages can be stored
		newUser := model.User{PhoneNumber: phone}
		if err := repository.CreateUser(&newUser); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
			return
		}
		user = &newUser
	}

	message := model.Message{
		UserID:       user.ID,
		ContactPhone: req.ContactNumber,
		Content:      req.Message,
		Direction:    req.Direction,
		CreatedAt:    time.Now(),
	}

	if err := repository.SaveMessage(&message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save message"})
		return
	}

	// ensure contact exists for this user/contact number
	if _, err := repository.GetContactByNumber(user.ID, req.ContactNumber); err != nil {
		// create a minimal contact (ignore create errors)
		_ = repository.CreateContact(&model.Contact{
			UserID:        user.ID,
			ContactNumber: req.ContactNumber,
		})
	}

	c.JSON(http.StatusOK, gin.H{"status": "saved"})
}
