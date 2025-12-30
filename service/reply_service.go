package service

import (
	"context"
	"fmt"
	"log"
	"os"
	"smart-reply/model"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

// GenerateReplies returns up to 5 suggestions. If OpenAI is unavailable or the API key
// is missing/invalid, it falls back to simple canned replies derived from the latest
// incoming message or initiative prompts.
func GenerateReplies(history []model.Message, newMessage string) []string {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if strings.TrimSpace(apiKey) == "" {
		log.Println("OPENAI_API_KEY is not set — using fallback replies")
		return fallbackReplies(history, newMessage)
	}

	client := openai.NewClient(apiKey)

	var conversation string
	for _, msg := range history {
		if msg.Direction == "IN" {
			conversation += "Contact: " + msg.Content + "\n"
		} else {
			conversation += "User: " + msg.Content + "\n"
		}
	}

	// If there's no history, instruct the model to generate replies based only on the
	// current incoming message and assume a friendly chat context.
	var prompt string
	if len(history) == 0 {
		prompt = `You are a smart reply assistant for WhatsApp.

Instructions:
1. There is no prior conversation history. Use only the current incoming message to generate replies.
2. Detect the language and tone of the incoming message and match them.
3. Generate 5 short, natural reply suggestions the user could send in response.
4. Prefer friendly, conversational phrasing appropriate for WhatsApp.

Incoming message:
` + newMessage + `
User replies:
`
	} else {
		prompt = `You are a smart reply assistant for WhatsApp.

Instructions:
1. Detect the language used in the conversation (English, Hindi, Hinglish, etc).
2. Detect the tone (casual, formal, professional, friendly).
3. Generate 5 reply suggestions.
4. Replies MUST match the detected language and tone.
5. Keep replies short and natural for chat apps.

Conversation history:
` + conversation + `
Contact: ` + newMessage + `
User replies:
`
	}

	resp, err := client.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: "gpt-4o-mini",
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: "You generate WhatsApp-style smart replies.",
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: prompt,
				},
			},
			Temperature: 0.7,
		},
	)

	if err != nil {
		// Log the error so we can debug (network, auth, model errors, etc.)
		log.Printf("OpenAI CreateChatCompletion error: %v\n", err)
		return fallbackReplies(history, newMessage)
	}

	var replies []string
	for _, choice := range resp.Choices {
		// trim whitespace and split multi-line outputs if needed
		text := strings.TrimSpace(choice.Message.Content)
		if text != "" {
			replies = append(replies, text)
		}
	}

	if len(replies) == 0 {
		return fallbackReplies(history, newMessage)
	}

	return replies
}

func ExtractIncomingTexts(messages []model.Message) []string {
	var texts []string
	for _, msg := range messages {
		if msg.Direction == "IN" {
			texts = append(texts, msg.Content)
		}
	}
	return texts
}

// fallbackReplies produces simple reply suggestions when the AI is unavailable.
func fallbackReplies(history []model.Message, newMessage string) []string {
	// prefer the incoming (newMessage) if present
	if strings.TrimSpace(newMessage) != "" {
		// small set of contextual canned replies
		return []string{
			fmt.Sprintf("Sure — %s", shortReply(newMessage)),
			fmt.Sprintf("Okay, %s", shortReply(newMessage)),
			"Sounds good!", "On it", "Thanks for letting me know",
		}
	}

	// if history has incoming messages, use the latest one
	incoming := ExtractIncomingTexts(history)
	if len(incoming) > 0 {
		last := incoming[len(incoming)-1]
		return []string{
			fmt.Sprintf("Got it — %s", shortReply(last)),
			"Okay, noted.",
			"Thanks for the update.",
			"Will get back to you soon.",
			"Sounds good!",
		}
	}

	// no context — initiative prompts
	return []string{"Hi", "Hello", "Hey there!", "How can I help?", "Good to hear from you"}
}

// shortReply extracts a short echo or action prompt from the incoming text.
func shortReply(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// return first few words up to ~6 words
	parts := strings.Fields(s)
	if len(parts) <= 6 {
		return strings.Join(parts, " ")
	}
	return strings.Join(parts[:6], " ") + "..."
}
