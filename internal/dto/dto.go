package dto

import "github.com/Ablyamitov/bot/internal/entity"

type Event struct {
	Title     string `json:"title"`
	StartTime string `json:"start_time"`
	URL       string `json:"url"`
	Link      string `json:"message_link"`
}

type Chat struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	UserID int    `json:"user_id"`
}

type User struct {
	ID         int    `json:"id"`
	UserChatID int    `json:"user_chat_id"`
	Username   string `json:"username"`
}

func MapUserEntityToDTO(user entity.User) User {
	return User{
		ID:         user.ID,
		UserChatID: user.UserChatID,
		Username:   user.Username,
	}
}

func MapChatEntityToChat(chat entity.Chat) Chat {
	return Chat{
		ID:     chat.ID,
		Name:   chat.Name,
		UserID: chat.UserID,
	}
}

func MapChatEntitySliceToChatDTOSlice(chat []entity.Chat) []Chat {
	chatEntities := make([]Chat, 0)
	for _, c := range chat {
		chatEntities = append(chatEntities, Chat{
			ID:     c.ID,
			Name:   c.Name,
			UserID: c.UserID,
		})
	}
	return chatEntities
}

func MapChatDTOToChatEntity(chat Chat) entity.Chat {
	return entity.Chat{
		ID:     chat.ID,
		Name:   chat.Name,
		UserID: chat.UserID,
	}
}

func MapChatDTOSliceToChatEntitySlice(chat []Chat) []entity.Chat {
	chatEntities := make([]entity.Chat, 0)
	for _, c := range chat {
		chatEntities = append(chatEntities, entity.Chat{
			ID:     c.ID,
			Name:   c.Name,
			UserID: c.UserID,
		})
	}
	return chatEntities
}
