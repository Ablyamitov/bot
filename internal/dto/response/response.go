package response

import "github.com/Ablyamitov/bot/internal/dto"

type Catalog struct {
	Category string      `json:"category"`
	Events   []dto.Event `json:"events"`
	Channels []struct {
		Username string      `json:"username"`
		Events   []dto.Event `json:"events"`
	} `json:"channels"`
}

type Chat struct {
	Name     string `json:"name"`
	Category string `json:"category"`
}

type EventCategory struct {
	Event    dto.Event `json:"event"`
	Category string    `json:"category"`
}
