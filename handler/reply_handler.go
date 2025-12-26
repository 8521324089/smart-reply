package handler

import (
	"net/http"

	"smartreply/model"
	"smartreply/prompt"
	"smartreply/rules"
	"smartreply/service"

	"github.com/gin-gonic/gin"
)

func GenerateReply(c *gin.Context) {
	var req model.GenerateReplyRequest

	// @RequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	// Get tone rules
	rule := rules.GetToneRules(req.Tone)

	// Build prompt
	p := prompt.BuildPrompt(req.Message, rule)

	// Call service
	replies, err := service.GenerateReplies(p)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI failed"})
		return
	}

	// @ResponseBody
	c.JSON(http.StatusOK, model.GenerateReplyResponse{
		Replies: replies,
	})
}
