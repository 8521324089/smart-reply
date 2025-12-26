package service

import (
	"fmt"
)

func GenerateReplies(prompt string) ([]string, error) {

	// TEMP: Mock response (before AI integration)
	replies := []string{
		"Thank you for your message. I will review this and get back to you shortly.",
		"I appreciate the update. I will respond with details soon.",
		"Thanks for reaching out. I will take a look and follow up.",
	}

	fmt.Println("PROMPT SENT TO AI:")
	fmt.Println(prompt)

	return replies, nil
}
