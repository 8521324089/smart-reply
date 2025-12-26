package rules

type ToneRules struct {
	Tone         string
	BlockedWords []string
	MaxWords     int
	AllowEmojis  bool
}

func GetToneRules(tone string) ToneRules {
	switch tone {
	case "formal":
		return ToneRules{
			Tone:         "formal",
			BlockedWords: []string{"hey", "bro", "lol"},
			MaxWords:     80,
			AllowEmojis:  false,
		}
	case "casual":
		return ToneRules{
			Tone:        "casual",
			AllowEmojis: true,
		}
	default:
		return ToneRules{
			Tone:    "neutral",
			MaxWords: 100,
		}
	}
}
