package updater

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Ablyamitov/bot/internal/builder"
	boterror "github.com/Ablyamitov/bot/internal/error"
	"github.com/Ablyamitov/bot/internal/message"
	"github.com/Ablyamitov/bot/internal/message/mode"
	"github.com/Ablyamitov/bot/internal/service"
	npb "github.com/Ablyamitov/protobuf-notification/proto"
	tgbotapi "github.com/Ablyamitov/telegram-bot-api/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	minChatNameCharCount = 4
	ParseMode            = "MarkdownV2"
	maxMessageLength     = 4096
	AuthorizationURL     = "https://organizerbot.dev.stagingmonster.com?token=%s&chat_id=%d"
)

type BotUpdater struct {
	service            *service.BotService
	notificationClient npb.NotificationServiceClient
}

func NewBotUpdater(service *service.BotService, client npb.NotificationServiceClient) *BotUpdater {
	return &BotUpdater{
		service:            service,
		notificationClient: client,
	}
}

func (h *BotUpdater) HandleEmailSettings(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	chatID := update.Message.Chat.ID

	setUpAuthTokenReq := &npb.SetUpAuthTokenRequest{UserChatId: chatID}
	resp, err := h.notificationClient.SetUpAuthToken(context.Background(), setUpAuthTokenReq)
	if err != nil {
		log.Println("Ошибка получения токена:", err)
		h.sendErrorMessage(bot, chatID, err, "Ошибка получения токена аутентификации.")
		return
	}
	token := resp.Token
	webAppURL := fmt.Sprintf(
		AuthorizationURL,
		//"http://localhost:5173?token=%s&chat_id=%d",
		token,
		chatID,
	)

	// Создаем кнопку WebApp
	btn := tgbotapi.NewInlineKeyboardButtonWebApp("Войти", webAppURL)
	keyboard := tgbotapi.NewInlineKeyboardMarkup([]tgbotapi.InlineKeyboardButton{btn})

	msg := tgbotapi.NewMessage(chatID, "Нажмите кнопку ниже, чтобы войти:")
	msg.ReplyMarkup = keyboard

	_, err = bot.Send(msg)
	if err != nil {
		log.Println("Ошибка отправки сообщения:", err)
		h.sendErrorMessage(bot, chatID, err, "Не удалось открыть настройки.")
	}
}
func (h *BotUpdater) HandleToggleNotification(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	chatID := update.Message.Chat.ID

	updateReceiveEmailReq := &npb.UpdateReceiveEmailRequest{UserChatId: chatID}

	updateReceiveEmailRes, err := h.notificationClient.UpdateReceiveEmail(context.Background(), updateReceiveEmailReq)

	rStatus := status.Convert(err)
	if rStatus != nil {
		switch rStatus.Code() {
		case codes.NotFound:
			h.sendErrorMessage(bot, chatID, err, message.EmailNotConfiguredYetMessage)
			return
		default:
			h.sendErrorMessage(bot, chatID, err, message.ErrToChangeEmailNotification)
			return
		}
	}
	enabled := updateReceiveEmailRes.ReceiveEmail

	stat := "включены"
	if !enabled {
		stat = "отключены"
	}

	h.sendMessage(bot, chatID, fmt.Sprintf("Email-уведомления %s.", stat))
}

func (h *BotUpdater) HandleSendMail(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	chatID := update.Message.Chat.ID
	args := strings.Split(update.Message.Text, " ")
	if len(args) < 2 {
		h.sendMessage(bot, chatID, "Используйте: /send_mail to@email.com")
		return
	}

	email := args[1]
	if strings.Contains(email, "@") && len(strings.Split(email, "@")) < 2 {
		h.sendMessage(bot, chatID, "Некорректный e-mail")
		return
	}
	err := h.service.SendMail(chatID, email)

	if err != nil {
		h.sendErrorMessage(bot, chatID, err, "Ошибка отправки")
		return
	}

	h.sendMessage(bot, chatID, fmt.Sprintf("События доставлены на почту %s", email))
}

func (h *BotUpdater) HandleCalendar(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	method := "botHandler.HandleCalendar"
	chatID := update.Message.Chat.ID
	now := time.Now()
	events, err := h.service.GetEventsByDate(chatID, now.Year(), now.Month())
	switch {
	case errors.Is(err, boterror.ErrGettingChatsList) || errors.Is(err, boterror.ErrGettingEvents):
		h.sendErrorMessage(bot, chatID, err, message.ErrorGettingCalendar)
	case errors.Is(err, boterror.ErrNoAddedChats):
		h.sendErrorMessage(bot, chatID, err, message.NoAddedChatsMessage)
	case errors.Is(err, boterror.ErrNoEvents):
		h.sendErrorMessage(bot, chatID, err, message.NoEventsYet)
	default:

		calendarKeyboardBuilder := builder.NewCalendarKeyboardBuilder(now.Year(), now.Month(), events)
		keyboard := calendarKeyboardBuilder.BuildKeyboard()
		msg := tgbotapi.NewMessage(chatID, message.SelectDateMessage)
		msg.ReplyMarkup = keyboard

		_, err = bot.Send(msg)
		if err != nil {
			log.Printf("%s: %v: %v", method, boterror.ErrSending, err)
			return
		}
	}
}

func (h *BotUpdater) HandleCallbackCalendar(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	method := "botHandler.HandleCallbackCalendar"
	callback := update.CallbackQuery
	data := callback.Data

	chatID := callback.Message.Chat.ID
	var year, month int
	if _, err := fmt.Sscanf(data, "month:%d:%d", &year, &month); err == nil {

		events, err := h.service.GetEventsByDate(chatID, year, time.Month(month))
		if err != nil {
			h.sendErrorMessage(bot, chatID, err, message.ErrorGettingEventsListMessage)
			return
		}
		calendarKeyboardBuilder := builder.NewCalendarKeyboardBuilder(year, time.Month(month), events)
		keyboard := calendarKeyboardBuilder.BuildKeyboard()
		msg := tgbotapi.NewEditMessageReplyMarkup(chatID, callback.Message.MessageID, keyboard)
		_, err = bot.Send(msg)
		if err != nil {
			log.Printf("%s: %v: %v", method, boterror.ErrSending, err)
			return
		}
		return
	}

	var date string
	if _, err := fmt.Sscanf(data, "day:%s", &date); err == nil {
		events, err := h.service.GetEventsByDay(chatID, date)
		if err != nil {
			h.sendErrorMessage(bot, chatID, err, message.EscapeMarkdownV2(message.NoEventsByDay+data))
			return
		}
		calendarMessageBuilder := builder.NewCalendarEventsMessageBulder(events, date)
		calendarMessage := calendarMessageBuilder.BuildMessage()
		msg := tgbotapi.NewMessage(chatID, calendarMessage)
		msg.ParseMode = ParseMode
		msg.DisableWebPagePreview = true
		_, err = bot.Send(msg)
		if err != nil {
			log.Printf("%s: %v: %v", method, boterror.ErrSending, err)
			return
		}
	}
}

func (h *BotUpdater) HandleReset(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	chatID := update.Message.Chat.ID
	err := h.service.Reset(chatID)
	switch {
	case errors.Is(err, boterror.ErrResetingBot):
		h.sendErrorMessage(bot, chatID, err, message.ErrorResetingBotMessage)
	case errors.Is(err, boterror.ErrAlreadyReseted):
		h.sendErrorMessage(bot, chatID, err, message.AlreadyResetedMessage)
	default:
		h.sendMessage(bot, chatID, message.SuccessfullyResetMessage)
	}

}

func (h *BotUpdater) HandleAddChat(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	chatID := update.Message.Chat.ID
	rawInput := update.Message.CommandArguments()
	if rawInput == "" {
		h.sendErrorMessage(bot, chatID, fmt.Errorf("raw chat name"), message.SpecifyChatNameMessage)
		return
	}

	username, err := parseChatUsername(rawInput)
	if err != nil {
		h.sendErrorMessage(bot, chatID, err, message.AddChatIncorrectChatNameFormatMessage)
		return
	}

	if utf8.RuneCountInString(username) < minChatNameCharCount {
		h.sendErrorMessage(bot, chatID, err, message.AtLeastFourCharactersMessage)
		return
	}

	username = strings.TrimPrefix(username, "@")

	err = h.service.AddChat(chatID, username)

	if errors.Is(err, boterror.ErrNoRegistered) {
		h.sendErrorMessage(bot, chatID, err, message.ErrUserNotRegistered)
		return
	}

	if errors.Is(err, boterror.ErrChatAlreadyExist) {
		h.sendErrorMessage(bot, chatID, err, message.ChatAlreadyExistMessage)
		return
	}

	if errors.Is(err, boterror.ErrIncorrectChatName) {
		h.sendErrorMessage(bot, chatID, err, message.AddChatNonExistentChatNameMessage)
		return
	}
	if errors.Is(err, boterror.ErrAddingChat) {
		h.sendErrorMessage(bot, chatID, err, message.ErrAddChatMessage)
		return
	}

	h.sendMessage(bot, chatID, message.ChatSuccessfullyAddedMessage+username)
	h.sendFriendlyMessage(bot, update.Message.Chat.ID, message.AddChatFriendlyMessage)

}

func (h *BotUpdater) HandlePrepareDeleting(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	chatID := update.Message.Chat.ID
	rawInput := update.Message.CommandArguments()
	if rawInput != "" {
		username, err := parseChatUsername(rawInput)
		if err != nil {
			h.sendErrorMessage(bot, chatID, err, message.DeleteChatIncorrectChatNameFormatMessage)
			return
		}
		if utf8.RuneCountInString(username) < minChatNameCharCount {
			h.sendErrorMessage(bot, chatID, err, message.AtLeastFourCharactersMessage)
			return
		}

		err = h.service.DeleteChat(chatID, username)

		switch {
		case errors.Is(err, boterror.ErrChatNotExist):
			h.sendErrorMessage(bot, chatID, err, message.ErrorGettingChatMessage)
		case errors.Is(err, boterror.ErrDeletingChat):
			h.sendErrorMessage(bot, chatID, err, message.ErrorDeletingChatMessage)
		default:
			h.sendMessage(bot, chatID, "Чат "+username+" был удален")
		}
		return
	}

	chats, err := h.service.PrepareDeleting(chatID)

	switch {
	case errors.Is(err, boterror.ErrGettingChatsList):
		h.sendErrorMessage(bot, chatID, err, message.ErrorGettingChatsListMessage)
	case errors.Is(err, boterror.ErrNoAddedChats):
		h.sendErrorMessage(bot, chatID, err, message.NoAddedChatsMessage)
	default:
		var rows [][]tgbotapi.InlineKeyboardButton
		for _, chat := range chats {
			row := tgbotapi.NewInlineKeyboardButtonData(chat.Name, "delete:"+chat.Name)
			rows = append(rows, tgbotapi.NewInlineKeyboardRow(row))
		}

		msg := tgbotapi.NewMessage(chatID, message.SelectChatToDeleteMessage)
		msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(rows...)
		_, err = bot.Send(msg)
		if err != nil {
			log.Printf("Error sending message: %v", err)
		}
	}

}

func (h *BotUpdater) HandleGetEvents(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	method := "botHandler.HandleGetEvents"
	chatID := update.Message.Chat.ID
	rawInput := update.Message.CommandArguments()
	if rawInput != "" {
		username, err := parseChatUsername(rawInput)
		if err != nil {
			h.sendErrorMessage(bot, chatID, err, message.GetEventsChatIncorrectChatNameFormatMessage)
			return
		}
		if utf8.RuneCountInString(username) < minChatNameCharCount {
			h.sendErrorMessage(bot, chatID, err, message.AtLeastFourCharactersMessage)
			return
		}

		events, err := h.service.GetEventsByChatName(chatID, username)

		switch {
		case errors.Is(err, boterror.ErrChatNotAdded):
			h.sendErrorMessage(bot, chatID, err, message.ErrorChatNotAddedMessage)
		case errors.Is(err, boterror.ErrGettingChatsList):
			h.sendErrorMessage(bot, chatID, err, message.ErrorGettingEventsCategoriesList)
		case errors.Is(err, boterror.ErrGettingEvents):
			h.sendErrorMessage(bot, chatID, err, message.ErrGettingEventsList)
		case errors.Is(err, boterror.ErrNoEvents):
			h.sendErrorMessage(bot, chatID, err, message.NoEventsYet)
		default:
			chatEventsMessageBuilder := builder.NewChatEventsMessageBuilder(events, username, "")
			chatEventsMessage := chatEventsMessageBuilder.BuildMessage()

			chatEventsKeyboardBuilder := builder.NewChatEventsKeyboardBuilder(username)
			keyboard := chatEventsKeyboardBuilder.BuildKeyboard()
			msg := tgbotapi.NewMessage(chatID, chatEventsMessage)
			msg.ReplyMarkup = keyboard

			msg.ParseMode = ParseMode
			msg.DisableWebPagePreview = true
			_, err = bot.Send(msg)
			if err != nil {
				log.Printf("%s: %v: %v", method, boterror.ErrSending, err)
				return
			}
		}
		return
	}

	categories, err := h.service.GetCategories(chatID)

	switch {
	case errors.Is(err, boterror.ErrGettingChatsList):
		h.sendErrorMessage(bot, chatID, err, message.ErrorGettingEventsCategoriesList)
	case errors.Is(err, boterror.ErrGettingCategoriesList):
		h.sendErrorMessage(bot, chatID, err, message.ErrorGettingEventsListMessage)
	case errors.Is(err, boterror.ErrProcessingData):
		h.sendErrorMessage(bot, chatID, err, message.ErrorProcessingDataMessage)
	case errors.Is(err, boterror.ErrNoAddedChats):
		h.sendErrorMessage(bot, chatID, err, message.HaveNotAddedAnyChatsMessage)
	case errors.Is(err, boterror.ErrNoCategories):
		h.sendErrorMessage(bot, chatID, err, message.NoEventsYet)
	default:
		if len(categories) == 1 {
			category := categories[0]
			eventsCategories, err := h.service.GetEvents(chatID, category)
			switch {
			case errors.Is(err, boterror.ErrGettingChatsList):
				h.sendErrorMessage(bot, chatID, err, message.ErrGettingEventsList)
			case errors.Is(err, boterror.ErrGettingEvents):
				h.sendErrorMessage(bot, chatID, err, message.ErrGettingEventsList)
			case errors.Is(err, boterror.ErrProcessingData):
				h.sendErrorMessage(bot, chatID, err, message.ErrorProcessingDataMessage)
			default:
				eventsMessageBuilder := builder.NewEventsMessageBuilder(eventsCategories, category, "", true)
				eventsMessage := eventsMessageBuilder.BuildMessage()

				msg := tgbotapi.NewMessage(chatID, eventsMessage)
				msg.ParseMode = ParseMode
				msg.DisableWebPagePreview = true
				_, err = bot.Send(msg)
				if err != nil {
					log.Printf("Error sending message: %v", err)
					return
				}
				return
			}
		}
		var buttons [][]tgbotapi.InlineKeyboardButton
		for _, category := range categories {
			button := tgbotapi.NewInlineKeyboardButtonData(category, "category:"+category)
			buttons = append(buttons, tgbotapi.NewInlineKeyboardRow(button))
		}

		buttons = append(buttons, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(message.AllCategoriesButtonMessage, fmt.Sprintf("category:%s", message.AllEventCategory)),
		))

		msg := tgbotapi.NewMessage(chatID, message.SelectCategoryMessage)
		msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(buttons...)
		_, err = bot.Send(msg)
		if err != nil {
			log.Printf("Error sending message: %v", err)
		}
	}
}

func (h *BotUpdater) HandleGetChats(bot *tgbotapi.BotAPI, update tgbotapi.Update) {

	chatID := update.Message.Chat.ID
	chatsResponse, err := h.service.GetChats(chatID)
	switch {
	case errors.Is(err, boterror.ErrGettingChatsList):
		h.sendErrorMessage(bot, chatID, err, message.ErrorGettingChats)
	case errors.Is(err, boterror.ErrProcessingData):
		h.sendErrorMessage(bot, chatID, err, message.ErrorProcessingDataMessage)
	case errors.Is(err, boterror.ErrNoAddedChats):
		h.sendErrorMessage(bot, chatID, err, message.HaveNotAddedAnyChatsMessage)
	default:
		chatMessageBuilder := builder.NewChatsMessageBuilder(chatsResponse)
		chatsMessage := chatMessageBuilder.BuildMessage()

		h.sendMessage(bot, chatID, chatsMessage)
		h.sendFriendlyMessage(bot, chatID, message.ChatsFriendlyMessage)
	}
}

func (h *BotUpdater) HandleStartCommand(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	chatID := update.Message.Chat.ID
	username := update.Message.Chat.UserName
	err := h.service.AddUser(chatID, username)

	switch {
	case errors.Is(err, boterror.ErrAlreadyRegistered):
		h.sendErrorMessage(bot, chatID, err, message.AlreadyRegisteredMessage)
	case errors.Is(err, boterror.ErrAddingUser):
		h.sendErrorMessage(bot, chatID, err, message.ErrorAddingUserMessage)
	default:
		h.sendMessage(bot, chatID, message.SuccessfullyRegisteredMessage)
		h.sendFriendlyMessage(bot, chatID, message.StartFriendlyMessage)
	}
	//TODO: УБРАТЬ КОММЕНТЫ
	//err = h.emailService.CreateUserProfile(int(chatID))
	//if err != nil {
	//	log.Printf("error to create user profile: %v", err)
	//}
}

func (h *BotUpdater) HandleCallbackEventCategory(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	method := "botHandler.HandleCallbackEventCategory"
	callback := update.CallbackQuery
	callbackData := callback.Data

	parts := strings.Split(callbackData, ":")
	if len(parts) < 2 {
		log.Printf("%s: %v: %s", method, boterror.ErrInvalidCallbackData, callbackData)
		return
	}

	category := parts[1]
	chatID := update.CallbackQuery.Message.Chat.ID
	events, err := h.service.GetEvents(chatID, category)

	switch {
	case errors.Is(err, boterror.ErrGettingChatsList):
		h.sendErrorMessage(bot, chatID, err, message.ErrGettingEventsList)
	case errors.Is(err, boterror.ErrGettingEvents):
		h.sendErrorMessage(bot, chatID, err, message.ErrGettingEventsList)
	case errors.Is(err, boterror.ErrProcessingData):
		h.sendErrorMessage(bot, chatID, err, message.ErrorProcessingDataMessage)
	case errors.Is(err, boterror.ErrNoEvents):
		noEventsMessage := fmt.Sprintf("%s '%s'.", message.NoEventsByCategoryYet, category)
		if category == message.AllEventCategory {
			noEventsMessage = fmt.Sprintf(message.NoEventsYet)
		}
		h.sendMessage(bot, chatID, noEventsMessage)
	default:
		eventsMessageBuilder := builder.NewEventsMessageBuilder(events, category, "", false)
		eventsMessage := eventsMessageBuilder.BuildMessage()

		eventsKeyboardBuilder := builder.NewEventsKeyboardBuilder(category)
		keyboard := eventsKeyboardBuilder.BuildKeyboard()

		sendLongMessage(bot, chatID, eventsMessage, keyboard)

		//msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, eventsMessage)
		//msg.ReplyMarkup = keyboard
		//
		//msg.ParseMode = ParseMode
		//msg.DisableWebPagePreview = true
		//_, err = bot.Send(msg)
		//if err != nil {
		//	log.Printf("%s: %v: %v", method, boterror.ErrSending, err)
		//	return
		//}
	}
}

func (h *BotUpdater) HandleCallbackEventFilter(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	method := "botHandler.HandleCallbackEventCategory"
	callback := update.CallbackQuery
	callbackData := callback.Data

	parts := strings.Split(callbackData, ":")
	if len(parts) < 2 {
		log.Printf("%s: %v: %s", method, boterror.ErrInvalidCallbackData, callbackData)
		return
	}

	category := parts[1]
	timeFilter := parts[2]
	chatID := update.CallbackQuery.Message.Chat.ID
	events, err := h.service.GetFilteredEvents(chatID, category, timeFilter)

	switch {
	case errors.Is(err, boterror.ErrGettingChatsList):
		h.sendErrorMessage(bot, chatID, err, message.ErrGettingEventsList)
	case errors.Is(err, boterror.ErrGettingEvents):
		h.sendErrorMessage(bot, chatID, err, message.ErrGettingEventsList)
	case errors.Is(err, boterror.ErrProcessingData):
		h.sendErrorMessage(bot, chatID, err, message.ErrorProcessingDataMessage)
	case errors.Is(err, boterror.ErrNoEvents):
		noEventsMessage := fmt.Sprintf("%s '%s'.", message.NoEventsByCategoryYet, category)
		if category == message.AllEventCategory {
			noEventsMessage = fmt.Sprintf(message.NoEventsYet)
		}
		h.sendMessage(bot, chatID, noEventsMessage)
	default:

		eventsMessageBuilder := builder.NewEventsMessageBuilder(events, category, timeFilter, false)
		filteredEventsMessage := eventsMessageBuilder.BuildMessage()

		eventsKeyboardBuilder := builder.NewEventsKeyboardBuilder(category)
		keyboard := eventsKeyboardBuilder.BuildKeyboard()
		sendLongMessage(bot, chatID, filteredEventsMessage, keyboard)

		//msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, filteredEventsMessage)
		//msg.ReplyMarkup = keyboard
		//msg.ParseMode = ParseMode
		//msg.DisableWebPagePreview = true
		//_, err = bot.Send(msg)
		//if err != nil {
		//	log.Printf("%s: %v: %v", method, boterror.ErrSending, err)
		//	return
		//}
	}
}

func (h *BotUpdater) HandleCallbackChatEventFilter(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	method := "botHandler.HandleCallbackChatEventCategory"
	callback := update.CallbackQuery
	callbackData := callback.Data

	parts := strings.Split(callbackData, ":")
	if len(parts) < 2 {
		log.Printf("%s: %v: %s", method, boterror.ErrInvalidCallbackData, callbackData)
		return
	}

	chatName := parts[1]
	timeFilter := parts[2]
	chatID := update.CallbackQuery.Message.Chat.ID
	events, err := h.service.GetFilteredChatEvents(chatID, chatName, timeFilter)

	switch {
	case errors.Is(err, boterror.ErrChatNotAdded):
		h.sendErrorMessage(bot, chatID, err, message.ErrorChatNotAddedMessage)
	case errors.Is(err, boterror.ErrGettingChatsList):
		h.sendErrorMessage(bot, chatID, err, message.ErrGettingEventsList)
	case errors.Is(err, boterror.ErrGettingEvents):
		h.sendErrorMessage(bot, chatID, err, message.ErrGettingEventsList)
	case errors.Is(err, boterror.ErrProcessingData):
		h.sendErrorMessage(bot, chatID, err, message.ErrorProcessingDataMessage)
	case errors.Is(err, boterror.ErrNoEvents):
		noChatEventsMessage := fmt.Sprintf("%s '%s'.", message.NoEventsByChatYet, chatName)
		h.sendMessage(bot, chatID, noChatEventsMessage)
	default:

		chatEventsMessageBuilder := builder.NewChatEventsMessageBuilder(events, chatName, timeFilter)
		filteredChatEventsMessage := chatEventsMessageBuilder.BuildMessage()

		chatEventsKeyboardBuilder := builder.NewChatEventsKeyboardBuilder(chatName)
		keyboard := chatEventsKeyboardBuilder.BuildKeyboard()

		sendLongMessage(bot, chatID, filteredChatEventsMessage, keyboard)

		//msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, filteredChatEventsMessage)
		//msg.ReplyMarkup = keyboard
		//msg.ParseMode = ParseMode
		//msg.DisableWebPagePreview = true
		//_, err = bot.Send(msg)
		//if err != nil {
		//	log.Printf("%s: %v: %v", method, boterror.ErrSending, err)
		//	return
		//}
	}
}

func (h *BotUpdater) HandleShowCatalog(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	//method := "botHandler.HandleShowCatalog"
	chatID := update.Message.Chat.ID
	catalogResponses, err := h.service.GetCatalog(chatID)
	switch {
	case errors.Is(err, boterror.ErrGettingChatsList):
		h.sendErrorMessage(bot, chatID, err, message.ErrGettingCatalog)
	case errors.Is(err, boterror.ErrGettingCatalog):
		h.sendErrorMessage(bot, chatID, err, message.ErrGettingCatalog)
	case errors.Is(err, boterror.ErrProcessingData):
		h.sendErrorMessage(bot, chatID, err, message.ErrorProcessingDataMessage)
	case errors.Is(err, boterror.ErrNoAddedChats):
		h.sendErrorMessage(bot, chatID, err, message.HaveNotAddedAnyChatsMessage)
	default:

		title := fmt.Sprintf("%s", message.CatalogTitleMessage)
		catalogMessageBuilder := builder.NewCatalogMessageBuilder(catalogResponses, true, title)
		catalogMessage := catalogMessageBuilder.BuildMessage()

		catalogKeyboardBuilder := builder.NewCatalogKeyboardBuilder(mode.ON, mode.OFF, "", false)
		keyboard := catalogKeyboardBuilder.BuildKeyboard()

		sendLongMessage(bot, chatID, catalogMessage, keyboard)

		//msg := tgbotapi.NewMessage(update.Message.Chat.ID, catalogMessage)
		//msg.ReplyMarkup = keyboard
		//msg.ParseMode = ParseMode
		//msg.DisableWebPagePreview = true
		//_, err = bot.Send(msg)
		//if err != nil {
		//	log.Printf("%s: %v: %v", method, boterror.ErrSending, err)
		//	return
		//}
	}

}

func (h *BotUpdater) HandleCallbackFilterCatalog(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	callback := update.CallbackQuery
	method := "botHandler.HandleCallbackFilterCatalog"
	callbackData := callback.Data

	parts := strings.Split(callbackData, ":")
	if len(parts) < 2 {
		log.Printf("%s: %v: %s", method, boterror.ErrInvalidCallbackData, callbackData)
		return
	}

	filter, curMode := parts[1], parts[2]

	chatID := update.CallbackQuery.Message.Chat.ID
	catalogResponses, err := h.service.GetFilteredCatalog(chatID, filter)
	switch {
	case errors.Is(err, boterror.ErrGettingChatsList):
		h.sendErrorMessage(bot, chatID, err, message.ErrGettingCatalog)
	case errors.Is(err, boterror.ErrGettingCatalog):
		h.sendErrorMessage(bot, chatID, err, message.ErrGettingCatalog)
	case errors.Is(err, boterror.ErrProcessingData):
		h.sendErrorMessage(bot, chatID, err, message.ErrorProcessingDataMessage)
	case errors.Is(err, boterror.ErrNoAddedChats):
		h.sendErrorMessage(bot, chatID, err, message.NoAddedChatsMessage)
	default:

		showChannels := curMode != string(mode.OFF)
		var changeMode mode.ButtonData
		if showChannels {
			changeMode = mode.OFF
		} else {
			changeMode = mode.ON
		}
		title := fmt.Sprintf("%s %s", message.CatalogTitleMessage, filter)
		catalogMessageBuilder := builder.NewCatalogMessageBuilder(catalogResponses, showChannels, title)
		catalogMessage := catalogMessageBuilder.BuildMessage()

		catalogKeyboardBuilder := builder.NewCatalogKeyboardBuilder(mode.ButtonData(curMode), changeMode, filter, true)
		keyboard := catalogKeyboardBuilder.BuildKeyboard()
		sendLongMessage(bot, chatID, catalogMessage, keyboard)
		//msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, catalogMessage)
		//msg.ReplyMarkup = keyboard
		//msg.ParseMode = ParseMode
		//msg.DisableWebPagePreview = true
		//_, err = bot.Send(msg)
		//if err != nil {
		//	log.Printf("%s: %v: %v", method, boterror.ErrSending, err)
		//	return
		//}
	}
}

func (h *BotUpdater) HandleCallbackModeCatalog(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	callback := update.CallbackQuery
	method := "botapi.HandleCallbackModeCatalog"
	callbackData := callback.Data
	parts := strings.Split(callbackData, ":")
	if len(parts) < 2 {
		log.Printf("%s: %v: %s", method, boterror.ErrInvalidCallbackData, callbackData)
		return
	}

	action, curMode := parts[0], parts[1]

	if action != "mode" {
		log.Printf("%s: %v: %s", method, boterror.ErrInvalidCallbackData, callbackData)
		return
	}
	chatID := update.CallbackQuery.Message.Chat.ID
	catalogResponses, err := h.service.GetModeCatalog(chatID, parts)

	switch {
	case errors.Is(err, boterror.ErrGettingChatsList):
		h.sendErrorMessage(bot, chatID, err, message.ErrGettingCatalog)
	case errors.Is(err, boterror.ErrGettingCatalog):
		h.sendErrorMessage(bot, chatID, err, message.ErrGettingCatalog)
	case errors.Is(err, boterror.ErrProcessingData):
		h.sendErrorMessage(bot, chatID, err, message.ErrorProcessingDataMessage)
	case errors.Is(err, boterror.ErrNoAddedChats):
		h.sendErrorMessage(bot, chatID, err, "Нет чатов")
	default:
		showChannels := curMode != string(mode.OFF)
		var changeMode mode.ButtonData
		if showChannels {
			changeMode = mode.OFF
		} else {
			changeMode = mode.ON
		}

		title := fmt.Sprintf("%s", message.CatalogTitleMessage)
		catalogMessageBuilder := builder.NewCatalogMessageBuilder(catalogResponses, showChannels, title)
		catalogMessage := catalogMessageBuilder.BuildMessage()

		timeFilter := ""
		if len(parts) > 3 {
			timeFilter = parts[3]
		}

		catalogKeyboardBuilder := builder.NewCatalogKeyboardBuilder(mode.ButtonData(curMode), changeMode, timeFilter, false)
		keyboard := catalogKeyboardBuilder.BuildKeyboard()
		sendLongMessage(bot, chatID, catalogMessage, keyboard)

		//msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, catalogMessage)
		//msg.ReplyMarkup = keyboard
		//msg.ParseMode = ParseMode
		//msg.DisableWebPagePreview = true
		//_, err = bot.Send(msg)
		//if err != nil {
		//	log.Printf("%s: %v: %v", method, boterror.ErrSending, err)
		//	return
		//}
	}

}

func (h *BotUpdater) HandleDeleteChatButton(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	callback := update.CallbackQuery
	callbackData := callback.Data

	chatName := strings.TrimPrefix(callbackData, "delete:")
	chatID := update.CallbackQuery.Message.Chat.ID

	err := h.service.DeleteChat(chatID, chatName)

	switch {
	case errors.Is(err, boterror.ErrChatNotExist):
		h.sendErrorMessage(bot, chatID, err, message.ErrorGettingChatMessage)
	case errors.Is(err, boterror.ErrDeletingChat):
		h.sendErrorMessage(bot, chatID, err, message.ErrorDeletingChatMessage)
	default:
		h.sendMessage(bot, chatID, "Чат "+chatName+" был удален")
	}
}

func (h *BotUpdater) sendMessage(bot *tgbotapi.BotAPI, chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	_, err := bot.Send(msg)
	if err != nil {
		log.Printf("Error sending message: %v", err)
	}
}

func (h *BotUpdater) sendErrorMessage(bot *tgbotapi.BotAPI, chatID int64, err error, errorMessage string) {
	if errors.Is(err, boterror.ErrSending) {
		log.Printf("Error sending message: %v", err)
		return
	}
	h.sendMessage(bot, chatID, errorMessage)
}

func (h *BotUpdater) sendFriendlyMessage(bot *tgbotapi.BotAPI, chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	_, err := bot.Send(msg)
	if err != nil {
		log.Printf("Error sending message: %v", err)
	}
}

func parseChatUsername(input string) (string, error) {
	if strings.HasPrefix(input, "@") {
		return input, nil
	}

	if strings.HasPrefix(input, "https://t.me/") {
		parts := strings.Split(input, "/")
		if len(parts) < 4 || parts[3] == "" {
			return "", fmt.Errorf("incorrect link format")
		}
		return "@" + parts[3], nil
	}

	return "", fmt.Errorf("incorrect format")
}

func sendLongMessage(bot *tgbotapi.BotAPI, chatID int64, text string, keyboard tgbotapi.InlineKeyboardMarkup) {
	for len(text) > 0 {
		if len(text) <= maxMessageLength {
			msg := tgbotapi.NewMessage(chatID, text)
			msg.ReplyMarkup = keyboard
			msg.ParseMode = ParseMode
			msg.DisableWebPagePreview = true
			_, err := bot.Send(msg)
			if err != nil {
				log.Printf("sendLongMessage: %v", err)
			}
			return
		}

		splitIndex := strings.LastIndex(text[:maxMessageLength], "\n\n")
		if splitIndex == -1 {
			splitIndex = maxMessageLength
		}

		msg := tgbotapi.NewMessage(chatID, text[:splitIndex])
		msg.ReplyMarkup = keyboard
		msg.ParseMode = ParseMode
		msg.DisableWebPagePreview = true
		_, err := bot.Send(msg)
		if err != nil {
			log.Printf("sendLongMessage: %v", err)
			return
		}

		text = text[splitIndex:]
		if len(text) > 0 && text[0] == '\n' {
			text = text[1:]
		}
	}
}
