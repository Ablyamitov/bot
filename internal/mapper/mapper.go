package mapper

import (
	"github.com/Ablyamitov/bot/internal/dto/response"
	epb "github.com/Ablyamitov/protobuf-event/proto"
)

func MapProtoChatsToChatsResponse(chatList *epb.ChatList) []response.Chat {
	var chats []response.Chat
	for _, chat := range chatList.Chats {
		chats = append(chats, response.Chat{
			Category: chat.Category,
			Name:     chat.Name,
		})
	}
	return chats
}
