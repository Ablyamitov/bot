package request

import (
	"github.com/Ablyamitov/bot/internal/dto"
)

type AddChat struct {
	Username string `json:"username"`
	ChatID   int    `json:"chat_id"`
}

type Chats struct {
	Chats []dto.Chat `json:"chats"`
}

type Events struct {
	Chats    []dto.Chat `json:"chats"`
	Category string     `json:"category"`
}

type FilteredEvents struct {
	Chats      []dto.Chat `json:"chats"`
	Category   string     `json:"category"`
	TimeFilter string     `json:"time_filter"`
}

type ChatEvents struct {
	Chat     dto.Chat `json:"chat"`
	ChatName string   `json:"chat_name"`
}

type FilteredChatEvents struct {
	Chat       dto.Chat `json:"chat"`
	ChatName   string   `json:"chat_name"`
	TimeFilter string   `json:"time_filter"`
}

type FilteredCatalog struct {
	Chats      []dto.Chat `json:"chats"`
	TimeFilter string     `json:"time_filter"`
}

type SendMail struct {
	FromChatID int        `json:"from_chat_id"`
	To         string     `json:"to"`
	Chats      []dto.Chat `json:"chats"`
}
