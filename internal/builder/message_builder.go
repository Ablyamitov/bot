package builder

import (
	"fmt"
	"strings"

	"github.com/Ablyamitov/bot/internal/dto"
	"github.com/Ablyamitov/bot/internal/dto/response"
	"github.com/Ablyamitov/bot/internal/message"
)

type MessageBuilder interface {
	BuildMessage() string
}

type EventsMessageBuilder struct {
	eventsCategories []response.EventCategory
	category         string
	timeFilter       string
	isSingleEvent    bool
}

type ChatEventsMessageBuilder struct {
	events     []dto.Event
	chatName   string
	timeFilter string
}

type ChatsMessageBuilder struct {
	chats []response.Chat
}

type CatalogMessageBuilder struct {
	catalogs     []response.Catalog
	showChannels bool
	title        string
}

type CalendarEventsMessageBuilder struct {
	events []dto.Event
	date   string
}

func NewEventsMessageBuilder(eventsCategories []response.EventCategory, category string, timeFilter string, isSingleEvent bool) MessageBuilder {
	return &EventsMessageBuilder{
		eventsCategories: eventsCategories,
		category:         category,
		timeFilter:       timeFilter,
		isSingleEvent:    isSingleEvent,
	}
}

func NewChatEventsMessageBuilder(events []dto.Event, chatName string, timeFilter string) MessageBuilder {
	return &ChatEventsMessageBuilder{
		events:     events,
		chatName:   chatName,
		timeFilter: timeFilter,
	}
}

func NewChatsMessageBuilder(chats []response.Chat) MessageBuilder {
	return &ChatsMessageBuilder{chats: chats}
}

func NewCatalogMessageBuilder(catalogResponses []response.Catalog, showChannels bool, title string) MessageBuilder {
	return &CatalogMessageBuilder{
		catalogs:     catalogResponses,
		showChannels: showChannels,
		title:        title,
	}
}

func NewCalendarEventsMessageBulder(events []dto.Event, date string) MessageBuilder {
	return &CalendarEventsMessageBuilder{
		events: events,
		date:   date,
	}
}
func (b *ChatsMessageBuilder) BuildMessage() string {
	var sb strings.Builder
	sb.WriteString("Вот ваши добавленные чаты:\n")
	for i, chat := range b.chats {
		sb.WriteString(fmt.Sprintf(
			"%d. Чат: %s\nКатегория: %s\n\n",
			i+1, chat.Name, chat.Category,
		))
	}
	return sb.String()
}

func (b *EventsMessageBuilder) BuildMessage() string {
	var sb strings.Builder

	if b.category == message.AllEventCategory {
		if b.timeFilter != "" {
			sb.WriteString(fmt.Sprintf("%s *%s*:\n", message.AllCurrentFilteredEvents, b.timeFilter))
		} else {
			sb.WriteString(fmt.Sprintf("%s:\n", message.AllCurrentEvents))
		}
	} else {
		if b.timeFilter != "" {
			sb.WriteString(fmt.Sprintf("%s '%s' *%s*:\n", message.AllCurrentFilteredEventsByCategory, message.EscapeMarkdownV2(b.category), b.timeFilter))
		} else {
			if b.isSingleEvent {
				sb.WriteString(fmt.Sprintf("%s:\n", message.AllCurrentEventsBySingleCategory))
			} else {
				sb.WriteString(fmt.Sprintf("%s '%s':\n", message.AllCurrentEventsByCategory, message.EscapeMarkdownV2(b.category)))
			}
		}
	}

	for _, eventCategory := range b.eventsCategories {
		if b.category == message.AllEventCategory {
			eventRow := fmt.Sprintf(
				"*Категория:* %s\n*Название:* %s\n*Начало:* %s\n*Ссылка:* %s\n*Перейти к сообщению:* %s\n\n",
				message.EscapeMarkdownV2(eventCategory.Category),
				message.EscapeMarkdownV2(eventCategory.Event.Title),
				message.EscapeMarkdownV2(eventCategory.Event.StartTime),
				message.EscapeMarkdownV2(eventCategory.Event.URL),
				message.EscapeMarkdownV2(eventCategory.Event.Link),
			)
			if eventCategory.Event.URL == "" {
				eventRow = fmt.Sprintf(
					"*Категория:* %s\n*Название:* %s\n*Начало:* %s\n*Перейти к сообщению:* %s\n\n",
					message.EscapeMarkdownV2(eventCategory.Category),
					message.EscapeMarkdownV2(eventCategory.Event.Title),
					message.EscapeMarkdownV2(eventCategory.Event.StartTime),
					message.EscapeMarkdownV2(eventCategory.Event.Link),
				)
			}
			sb.WriteString(eventRow)
		} else {
			eventRow := fmt.Sprintf(
				"*Название:* %s\n*Начало:* %s\n*Ссылка:* %s\n*Перейти к сообщению:* %s\n\n",
				message.EscapeMarkdownV2(eventCategory.Event.Title),
				message.EscapeMarkdownV2(eventCategory.Event.StartTime),
				message.EscapeMarkdownV2(eventCategory.Event.URL),
				message.EscapeMarkdownV2(eventCategory.Event.Link),
			)
			if eventCategory.Event.URL == "" {
				eventRow = fmt.Sprintf(
					"*Название:* %s\n*Начало:* %s\n*Перейти к сообщению:* %s\n\n",
					message.EscapeMarkdownV2(eventCategory.Event.Title),
					message.EscapeMarkdownV2(eventCategory.Event.StartTime),
					message.EscapeMarkdownV2(eventCategory.Event.Link),
				)
			}
			sb.WriteString(eventRow)
		}
	}

	if !b.isSingleEvent {
		sb.WriteString(fmt.Sprintf("\n%s", message.EventsClue))
	}
	return sb.String()
}

func (b *ChatEventsMessageBuilder) BuildMessage() string {
	var sb strings.Builder

	if b.timeFilter != "" {
		sb.WriteString(fmt.Sprintf("%s %s *%s*:\n", message.AllCurrentFilteredEventsByChat, message.EscapeMarkdownV2(b.chatName), b.timeFilter))
	} else {
		sb.WriteString(fmt.Sprintf("%s *%s*:\n", message.AllCurrentEventsByChat, message.EscapeMarkdownV2(b.chatName)))
	}

	for _, event := range b.events {
		eventRow := fmt.Sprintf(
			"*Название:* %s\n*Начало:* %s\n*Ссылка:* %s\n*Перейти к сообщению:* %s\n\n",
			message.EscapeMarkdownV2(event.Title),
			message.EscapeMarkdownV2(event.StartTime),
			message.EscapeMarkdownV2(event.URL),
			message.EscapeMarkdownV2(event.Link),
		)
		if event.URL == "" {
			eventRow = fmt.Sprintf(
				"*Название:* %s\n*Начало:* %s\n*Перейти к сообщению:* %s\n\n",
				message.EscapeMarkdownV2(event.Title),
				message.EscapeMarkdownV2(event.StartTime),
				message.EscapeMarkdownV2(event.Link),
			)
		}
		sb.WriteString(eventRow)
	}

	sb.WriteString(fmt.Sprintf("\n%s", message.EventsClue))
	return sb.String()
}

func (b *CatalogMessageBuilder) BuildMessage() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📜 *%s:* \n\n", message.EscapeMarkdownV2(b.title)))

	for _, catalog := range b.catalogs {
		sb.WriteString(fmt.Sprintf("📂 *%s*\n", message.EscapeMarkdownV2(catalog.Category)))

		if b.showChannels {
			for _, channel := range catalog.Channels {
				sb.WriteString(fmt.Sprintf("  📺 *%s*\n", message.EscapeMarkdownV2(channel.Username)))
				if len(channel.Events) == 0 {
					sb.WriteString("      🔸 _Событий пока нет_\n")
					continue
				}
				for _, event := range channel.Events {
					eventRow := fmt.Sprintf(
						"      🎟️ *%s*\n        ⏰ %s\n        🔗 [Ссылка](%s)\n        📩 [Перейти к сообщению](%s)\n\n",
						message.EscapeMarkdownV2(event.Title),
						message.EscapeMarkdownV2(event.StartTime),
						message.EscapeMarkdownV2(event.URL),
						message.EscapeMarkdownV2(event.Link),
					)
					if event.URL == "" {
						eventRow = fmt.Sprintf(
							"      🎟️ *%s*\n        ⏰ %s\n        📩 [Перейти к сообщению](%s)\n\n",
							message.EscapeMarkdownV2(event.Title),
							message.EscapeMarkdownV2(event.StartTime),
							message.EscapeMarkdownV2(event.Link),
						)
					}
					sb.WriteString(eventRow)
				}
			}
		} else {
			if len(catalog.Events) == 0 {
				sb.WriteString("  🔸 _Событий пока нет_\n\n")
				continue
			}
			for _, event := range catalog.Events {
				eventRow := fmt.Sprintf(
					"  🎟️ *%s*\n    ⏰ %s\n    🔗 [Ссылка](%s)\n    📩 [Перейти к сообщению](%s)\n\n",
					message.EscapeMarkdownV2(event.Title),
					message.EscapeMarkdownV2(event.StartTime),
					message.EscapeMarkdownV2(event.URL),
					message.EscapeMarkdownV2(event.Link),
				)
				if event.URL == "" {
					eventRow = fmt.Sprintf(
						"  🎟️ *%s*\n    ⏰ %s\n    📩 [Перейти к сообщению](%s)\n\n",
						message.EscapeMarkdownV2(event.Title),
						message.EscapeMarkdownV2(event.StartTime),
						message.EscapeMarkdownV2(event.Link),
					)
				}
				sb.WriteString(eventRow)
			}
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

func (b *CalendarEventsMessageBuilder) BuildMessage() string {
	announcementType := "анонс"
	streamType := "стрим"
	var sb strings.Builder
	if len(b.events) == 0 {
		return message.EscapeMarkdownV2(message.NoEventsByDay + b.date)
	}

	sb.WriteString(fmt.Sprintf("События на %s:\n\n", message.EscapeMarkdownV2(b.date)))

	for _, event := range b.events {
		eventRow := fmt.Sprintf(
			"*Тип:* %s\n*Название:* %s\n*Начало:* %s\n*Ссылка:* %s\n*Перейти к сообщению:* %s\n\n",
			streamType,
			message.EscapeMarkdownV2(event.Title),
			message.EscapeMarkdownV2(event.StartTime),
			message.EscapeMarkdownV2(event.URL),
			message.EscapeMarkdownV2(event.Link),
		)
		if event.URL == "" {
			eventRow = fmt.Sprintf(
				"*Тип:* %s\n*Название:* %s\n*Начало:* %s\n*Перейти к сообщению:* %s\n\n",
				announcementType,
				message.EscapeMarkdownV2(event.Title),
				message.EscapeMarkdownV2(event.StartTime),
				message.EscapeMarkdownV2(event.Link),
			)
		}
		sb.WriteString(eventRow)
	}
	return sb.String()
}
