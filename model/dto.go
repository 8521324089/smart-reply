package model

type GenerateReplyRequest struct {
	Message string `json:"message"`
	Tone    string `json:"tone"`
}

type GenerateReplyResponse struct {
	Replies []string `json:"replies"`
}
