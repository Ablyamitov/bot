package internal

import (
	"context"
	"log"
	"strings"

	"github.com/Ablyamitov/bot/internal/command"
	"github.com/Ablyamitov/bot/internal/service"
	"github.com/Ablyamitov/bot/internal/updater"
	npb "github.com/Ablyamitov/protobuf-notification/proto"
	tgbotapi "github.com/Ablyamitov/telegram-bot-api/v5"
)

const (
	UnknownCommandMessage = "Неизвестная команда"
	UnknownQueryMessage   = "Неизвестный запрос"
)

// Run - run bot
func Run(ctx context.Context,
	service *service.BotService,
	botToken string, updateOffset int,
	updateTimeout int,
	notificationClient npb.NotificationServiceClient) {
	bot, err := tgbotapi.NewBotAPI(botToken)
	if err != nil {
		log.Fatalf("Error creating bot: %v", err)
	}
	u := tgbotapi.NewUpdate(updateOffset)
	u.Timeout = updateTimeout
	updates := bot.GetUpdatesChan(u)

	botUpdater := updater.NewBotUpdater(service, notificationClient)

	for {
		select {
		case update := <-updates:
			handleUpdate(bot, botUpdater, update)
		case <-ctx.Done():
			log.Println("Finish bot")
			return
		}

	}
}

// handleUpdate processes a single update
func handleUpdate(bot *tgbotapi.BotAPI, handler *updater.BotUpdater, update tgbotapi.Update) {
	if update.Message != nil {
		handleCommand(bot, handler, update)
	} else if update.CallbackQuery != nil {
		handleCallbackQuery(bot, handler, update)
	}
}

// handleCommand handles commands from incoming messages
func handleCommand(bot *tgbotapi.BotAPI, handler *updater.BotUpdater, update tgbotapi.Update) {
	switch update.Message.Command() {
	case command.Start:
		handler.HandleStartCommand(bot, update)
	case command.AddChat:
		handler.HandleAddChat(bot, update)
	case command.DeleteChat:
		handler.HandlePrepareDeleting(bot, update)
	case command.Events:
		handler.HandleGetEvents(bot, update)
	case command.Chats:
		handler.HandleGetChats(bot, update)
	case command.ShowCatalog:
		handler.HandleShowCatalog(bot, update)
	case command.Reset:
		handler.HandleReset(bot, update)
	case command.Calendar:
		handler.HandleCalendar(bot, update)
	case command.ToggleNotification:
		handler.HandleToggleNotification(bot, update)
	case command.EmailSettings:
		handler.HandleEmailSettings(bot, update)
	default:
		sendUnknownCommandMessage(bot, update)
	}
}

// handleCallbackQuery processes callback queries from inline buttons
func handleCallbackQuery(bot *tgbotapi.BotAPI, handler *updater.BotUpdater, update tgbotapi.Update) {
	data := update.CallbackQuery.Data
	switch {
	case strings.HasPrefix(data, command.CallbackEventCategory):
		handler.HandleCallbackEventCategory(bot, update)
	case strings.HasPrefix(data, command.CallbackEventFilter):
		handler.HandleCallbackEventFilter(bot, update)
	case strings.HasPrefix(data, command.CallbackChatEventFilter):
		handler.HandleCallbackChatEventFilter(bot, update)
	case strings.HasPrefix(data, command.CallbackFilterCatalog):
		handler.HandleCallbackFilterCatalog(bot, update)
	case strings.HasPrefix(data, command.CallbackModeCatalog):
		handler.HandleCallbackModeCatalog(bot, update)
	case strings.HasPrefix(data, command.CallbackDelete):
		handler.HandleDeleteChatButton(bot, update)
	case strings.HasPrefix(data, command.CallbackCalendarMonth):
		handler.HandleCallbackCalendar(bot, update)
	case strings.HasPrefix(data, command.CallbackCalendarDay):
		handler.HandleCallbackCalendar(bot, update)
	case strings.HasPrefix(data, "noop"):
	default:
		sendUnknownCallbackMessage(bot, update)
	}
}

// sendUnknownCommandMessage sends a message for unknown commands.
func sendUnknownCommandMessage(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, UnknownCommandMessage)
	if _, err := bot.Send(msg); err != nil {
		log.Printf("Error to send message to user: %v", err)
	}
}

// sendUnknownCallbackMessage sends a message for unknown callback queries.
func sendUnknownCallbackMessage(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, UnknownQueryMessage)
	if _, err := bot.Send(msg); err != nil {
		log.Printf("Error to send callback query repsonse: %v", err)
	}
}
