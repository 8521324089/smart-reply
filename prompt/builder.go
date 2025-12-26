package prompt

import (
	"fmt"
	"smartreply/rules"
)

func BuildPrompt(message string, rule rules.ToneRules) string {
	return fmt.Sprintf(`
You are a reply assistant.

Rules:
- Tone: %s
- Max words: %d
- Do not use blocked words
- Emojis allowed: %t

Message:
"%s"

Generate 3 reply suggestions.
`, rule.Tone, rule.MaxWords, rule.AllowEmojis, message)
}
