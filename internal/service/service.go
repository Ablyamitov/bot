package service

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/Ablyamitov/bot/internal/dto"
	"github.com/Ablyamitov/bot/internal/dto/request"
	"github.com/Ablyamitov/bot/internal/dto/response"
	"github.com/Ablyamitov/bot/internal/entity"
	boterror "github.com/Ablyamitov/bot/internal/error"
	"github.com/Ablyamitov/bot/internal/layout"
	"github.com/Ablyamitov/bot/internal/repository"
	"github.com/Ablyamitov/bot/internal/url"
	epb "github.com/Ablyamitov/protobuf-event/proto"
)

var httpClient = &http.Client{
	Timeout: 20 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        20,
		MaxIdleConnsPerHost: 15,
		IdleConnTimeout:     90 * time.Second,
	},
}

type BotService struct {
	UserRepository     repository.UserRepository
	ChatRepository     repository.ChatRepository
	eventServiceClient epb.EventServiceClient
}

func NewBotService(userRepository repository.UserRepository,
	chatRepository repository.ChatRepository, eventServiceClient epb.EventServiceClient) *BotService {
	return &BotService{
		UserRepository:     userRepository,
		ChatRepository:     chatRepository,
		eventServiceClient: eventServiceClient,
	}
}

func (s *BotService) SendMail(chatID int64, email string) error {
	chats, err := s.ChatRepository.GetChatsByUserID(int(chatID))
	if err != nil {
		return err
	}
	sendMailRequest := request.SendMail{FromChatID: int(chatID), To: email, Chats: dto.MapChatEntitySliceToChatDTOSlice(chats)}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.sendRequest(ctx, url.SendMail, sendMailRequest, nil); err != nil {
		log.Println(err)
		return err
	}
	return nil
}

func (s *BotService) GetEventsByDate(chatID int64, year int, month time.Month) (map[string][]dto.Event, error) {
	method := "BotService.GetEventsByDate"
	events, err := s.GetAllEvents(chatID)
	if err != nil {
		return nil, err
	}

	filteredEvents := make(map[string][]dto.Event)
	for _, event := range events {
		eventTime, err := time.Parse(layout.DateTimeFormat, event.StartTime)
		if err != nil {
			eventTime, err = time.Parse(layout.DateFormat, event.StartTime)
			if err != nil {
				log.Printf("%s: error parsing date: %v", method, err)
				continue
			}
		}
		if eventTime.Year() == year && eventTime.Month() == month {
			dateKey := eventTime.Format(layout.DateFormat)
			filteredEvents[dateKey] = append(filteredEvents[dateKey], event)
		}
	}
	return filteredEvents, nil
}

func (s *BotService) GetEventsByDay(chatID int64, date string) ([]dto.Event, error) {
	method := "BotService.GetEventsByDay"
	events, err := s.GetAllEvents(chatID)
	if err != nil {
		return nil, err
	}

	var dayEvents []dto.Event
	for _, event := range events {
		eventTime, err := time.Parse(layout.DateTimeFormat, event.StartTime)
		if err != nil {
			eventTime, err = time.Parse(layout.DateFormat, event.StartTime)
			if err != nil {
				log.Printf("%s: error parsing date: %v", method, err)
				continue
			}
		}
		if eventTime.Format(layout.DateFormat) == date {
			dayEvents = append(dayEvents, event)
		}
	}
	return dayEvents, nil
}

func (s *BotService) GetAllEvents(chatID int64) ([]dto.Event, error) {
	eventCategory, err := s.GetEvents(chatID, "all")
	if err != nil {
		return nil, err
	}
	events := make([]dto.Event, len(eventCategory))
	for i := range eventCategory {
		events[i] = eventCategory[i].Event
	}
	return events, nil
}

// Reset - reseting bot
func (s *BotService) Reset(chatID int64) error {
	method := "botService.Reset"
	exist, err := s.UserRepository.ExistByUserChatID(int(chatID))
	if err != nil {
		log.Printf("%s: Error getting user: %v", method, err)
		return boterror.ErrResetingBot
	}
	if !exist {
		log.Printf("%s: User does not exist: %v", method, err)
		return boterror.ErrAlreadyReseted
	}

	/**/

	userChats, err := s.ChatRepository.GetChatsByUserID(int(chatID))
	if err != nil {
		return s.handleError(method, err, boterror.ErrResetingBot)
	}

	var uniqueChats []dto.Chat

	for _, chat := range userChats {
		ownerCount, err := s.ChatRepository.CountChatOwners(chat.Name)
		if err != nil {
			return s.handleError(method, err, boterror.ErrResetingBot)
		}
		if ownerCount == 1 { // Только один владелец — удаляемый пользователь
			uniqueChats = append(uniqueChats, dto.MapChatEntityToChat(chat))
		}
	}

	/**/

	err = s.UserRepository.DeleteByUserChatID(int(chatID))
	if err != nil {
		log.Printf("%s: Error deleting user: %v", method, err)
		return boterror.ErrResetingBot
	}

	/**/

	if len(uniqueChats) > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		resetRequest := request.Chats{Chats: uniqueChats}
		if err := s.sendRequest(ctx, url.Reset, resetRequest, nil); err != nil {
			log.Printf("error reset request: %v", err)
		}
	}

	/**/

	return nil
}

// AddChat - adding new chat
func (s *BotService) AddChat(chatID int64, username string) error {
	method := "botService.AddChat"

	_, err := s.UserRepository.GetUserByUserChatID(int(chatID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Printf("%s: User with chat_id = %d not registered", method, chatID)
			return s.handleError(method, err, boterror.ErrNoRegistered)
		}
		log.Printf("%s: errro to getting user %v", method, err)
		return s.handleError(method, err, boterror.ErrAddingChat)

	}

	_, err = s.ChatRepository.GetChatByUserIDAndName(int(chatID), username)

	if err == nil {
		log.Printf("%s: Chat %s already added", method, username)
		return boterror.ErrChatAlreadyExist
	}

	addChatRequest := request.AddChat{Username: username, ChatID: int(chatID)}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.sendRequest(ctx, url.AddChat, addChatRequest, nil); err != nil {
		if strings.Contains(err.Error(), "status: 404") {
			return s.handleError(method, err, boterror.ErrIncorrectChatName)
		}
		return s.handleError(method, err, boterror.ErrAddingChat)
	}

	if err := s.ChatRepository.AddChat(int(chatID), username); err != nil {
		return s.handleError(method, err, boterror.ErrAddingChat)
	}

	log.Printf("%s Chat saved", method)
	return nil

}

// PrepareDeleting - preparing to deleting chat by using buttons
func (s *BotService) PrepareDeleting(chatID int64) ([]entity.Chat, error) {
	method := "botService.PrepareDeleting"

	chats, err := s.ChatRepository.GetChatsByUserID(int(chatID))
	if err != nil {
		log.Printf("%s: Error getting chats list: %v", method, err)
		return nil, boterror.ErrGettingChatsList
	}

	if len(chats) == 0 {
		return chats, boterror.ErrNoAddedChats
	}
	return chats, nil
}

// GetCategories - getting chat categories list
func (s *BotService) GetCategories(chatID int64) ([]string, error) {
	method := "botService.GetCategories"

	//chats, err := s.ChatRepository.GetChatsByUserID(int(chatID))
	//if err != nil {
	//	log.Printf("%s: Error getting chats list: %v", method, err)
	//	return nil, boterror.ErrGettingChatsList
	//}
	//
	//if len(chats) == 0 {
	//	return nil, boterror.ErrNoAddedChats
	//}
	//
	//chatsRequest := request.Chats{Chats: dto.MapChatEntitySliceToChatDTOSlice(chats)}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var categories []string
	link := fmt.Sprintf("http://localhost:8080/api/categories/%d", chatID)
	if err := s.sendGetRequest(ctx, link, &categories); err != nil {
		return nil, s.handleError(method, err, boterror.ErrGettingCategoriesList)
	}

	if len(categories) == 0 {
		return categories, boterror.ErrNoCategories
	}

	//ctg, err := s.eventServiceClient.GetCategories(ctx, &epb.UserChatIDRequest{UserChatId: int32(chatID)})
	//if err != nil{
	//	return nil, err
	//}
	//categories := ctg.Categories
	return categories, nil

}

// GetChats - getting chats
func (s *BotService) GetChats(chatID int64) ([]response.Chat, error) {
	method := "botService.GetChats"
	//chats, err := s.ChatRepository.GetChatsByUserID(int(chatID))
	//if err != nil {
	//	log.Printf("%s: Error getting chats list: %v", method, err)
	//	return nil, boterror.ErrGettingChatsList
	//}
	//
	//chatsRequest := request.Chats{Chats: dto.MapChatEntitySliceToChatDTOSlice(chats)}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var chatsResponse []response.Chat
	link := fmt.Sprintf("http://localhost:8080/api/%d/chats", chatID)
	if err := s.sendGetRequest(ctx, link, &chatsResponse); err != nil {
		return nil, s.handleError(method, err, boterror.ErrGettingChatsList)
	}

	if len(chatsResponse) == 0 {
		return chatsResponse, boterror.ErrNoAddedChats
	}
	//chats, err := s.eventServiceClient.GetChats(ctx, &epb.UserChatIDRequest{UserChatId: int32(chatID)})
	//if err != nil{
	//	return nil, err
	//}
	//chatsResponse = mapper.MapProtoChatsToChatsResponse(chats)
	return chatsResponse, nil
}

// AddUser - add user
func (s *BotService) AddUser(chatID int64, username string) error {
	method := "botService.AddUser"

	_, err := s.UserRepository.GetUserByUserChatID(int(chatID))

	if err == nil {
		log.Printf("%s: User with chatID = %d already registered", method, chatID)
		return boterror.ErrAlreadyRegistered

	}

	err = s.UserRepository.AddUser(int(chatID), username)
	if err != nil {
		log.Printf("%s Error saving user: %v", method, err)
		return boterror.ErrAddingUser
	}
	log.Printf("%s User saved", method)
	return nil

}

func (s *BotService) GetEvents(chatID int64, category string) ([]response.EventCategory, error) {
	method := "botService.GetEvents"
	chats, err := s.ChatRepository.GetChatsByUserID(int(chatID))
	if err != nil {
		log.Printf("%s: Error getting chats list: %v", method, err)
		return nil, boterror.ErrGettingChatsList
	}

	if len(chats) == 0 {
		return nil, boterror.ErrNoAddedChats
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var eventsCategories []response.EventCategory

	link := fmt.Sprintf("http://localhost:8080/api/events/%d/%s", chatID, category)
	if err := s.sendGetRequest(ctx, link, &eventsCategories); err != nil {
		return nil, s.handleError(method, err, boterror.ErrGettingEvents)
	}

	if len(eventsCategories) == 0 {
		return eventsCategories, boterror.ErrNoEvents
	}

	return eventsCategories, nil
}

func (s *BotService) GetFilteredEvents(chatID int64, category, timeFilter string) ([]response.EventCategory, error) {
	method := "botService.GetFilteredEvents"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var eventsCategories []response.EventCategory
	link := fmt.Sprintf("http://localhost:8080/api/events/%d/%s/%s", chatID, category, timeFilter)
	if err := s.sendGetRequest(ctx, link, &eventsCategories); err != nil {
		return nil, s.handleError(method, err, boterror.ErrGettingEvents)
	}

	if len(eventsCategories) == 0 {
		return eventsCategories, boterror.ErrNoEvents
	}

	return eventsCategories, nil
}

func (s *BotService) GetFilteredChatEvents(chatID int64, chatName, timeFilter string) ([]dto.Event, error) {
	method := "botService.GetFilteredChatEvents"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var events []dto.Event
	link := fmt.Sprintf("http://localhost:8080/api/%s/events/%d/%s", chatName, chatID, timeFilter)
	if err := s.sendGetRequest(ctx, link, &events); err != nil {
		return nil, s.handleError(method, err, boterror.ErrGettingEvents)
	}

	if len(events) == 0 {
		return events, boterror.ErrNoEvents
	}

	return events, nil
}

func (s *BotService) GetEventsByChatName(chatID int64, chatName string) ([]dto.Event, error) {
	method := "botService.GetEvents"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var events []dto.Event
	link := fmt.Sprintf("http://localhost:8080/api/%s/events/%d", chatName, chatID)
	if err := s.sendGetRequest(ctx, link, &events); err != nil {
		return nil, s.handleError(method, err, boterror.ErrGettingEvents)
	}

	if len(events) == 0 {
		return events, boterror.ErrNoEvents
	}

	return events, nil
}

// GetCatalog - getting catalog
func (s *BotService) GetCatalog(chatID int64) ([]response.Catalog, error) {
	method := "botService.GetCatalog"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var catalogResponses []response.Catalog

	link := fmt.Sprintf("http://localhost:8080/api/catalog/%d", chatID)
	if err := s.sendGetRequest(ctx, link, &catalogResponses); err != nil {
		return nil, s.handleError(method, err, boterror.ErrGettingCatalog)
	}

	if len(catalogResponses) == 0 {
		return catalogResponses, boterror.ErrNoAddedChats
	}
	return catalogResponses, nil
}

// GetFilteredCatalog - getting filtered catalog
func (s *BotService) GetFilteredCatalog(chatID int64, timeFiler string) ([]response.Catalog, error) {
	method := "botService.GetFilteredCatalog"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var catalogResponses []response.Catalog
	link := fmt.Sprintf("http://localhost:8080/api/catalog/%d/%s", chatID, timeFiler)
	if err := s.sendGetRequest(ctx, link, &catalogResponses); err != nil {
		return nil, s.handleError(method, err, boterror.ErrGettingCatalog)
	}

	if len(catalogResponses) == 0 {
		return catalogResponses, boterror.ErrNoAddedChats
	}
	return catalogResponses, nil

}

// GetModeCatalog - getting catalog with given mode
func (s *BotService) GetModeCatalog(chatID int64, parts []string) ([]response.Catalog, error) {
	method := "botService.GetModeCatalog"

	//chats, err := s.ChatRepository.GetChatsByUserID(int(chatID))
	//if err != nil {
	//	log.Printf("%s: Error getting chats list: %v", method, err)
	//	return nil, boterror.ErrGettingChatsList
	//
	//}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var catalogResponses []response.Catalog

	if len(parts) > 2 && parts[2] == "filter-catalog" {

		filter := parts[3]
		//chatsRequest := request.FilteredCatalog{
		//	Chats:      dto.MapChatEntitySliceToChatDTOSlice(chats),
		//	TimeFilter: filter,
		//}

		link := fmt.Sprintf("http://localhost:8080/api/catalog/%d/%s", chatID, filter)
		if err := s.sendGetRequest(ctx, link, &catalogResponses); err != nil {
			return nil, s.handleError(method, err, boterror.ErrGettingCatalog)
		}
	} else {
		//chatsRequest := request.Chats{Chats: dto.MapChatEntitySliceToChatDTOSlice(chats)}
		link := fmt.Sprintf("http://localhost:8080/api/catalog/%d/mode", chatID)
		if err := s.sendGetRequest(ctx, link, &catalogResponses); err != nil {
			return nil, s.handleError(method, err, boterror.ErrGettingCatalog)
		}
	}

	if len(catalogResponses) == 0 {
		return catalogResponses, boterror.ErrNoAddedChats
	}

	return catalogResponses, nil
}

// DeleteChat - deleting chat
func (s *BotService) DeleteChat(chatID int64, chatName string) error {
	method := "botService.DeleteChat"

	chat, err := s.ChatRepository.GetChatByUserIDAndName(int(chatID), chatName)
	if err != nil {
		log.Printf("%s: Error getting chat: %v", method, err)
		return boterror.ErrChatNotExist
	}
	//TODO: отправить на сервер и проверить там

	var uniqueChats []dto.Chat
	ownerCount, err := s.ChatRepository.CountChatOwners(chat.Name)
	if err != nil {
		return s.handleError(method, err, boterror.ErrResetingBot)
	}
	if ownerCount == 1 {
		uniqueChats = append(uniqueChats, dto.MapChatEntityToChat(*chat))
	}

	err = s.ChatRepository.DeleteChatByName(chatName, int(chatID))
	if err != nil {
		log.Printf("%s: Error deleting chat: %v", method, err)
		return boterror.ErrDeletingChat
	}

	/**/

	if len(uniqueChats) > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		resetRequest := request.Chats{Chats: uniqueChats}
		if err := s.sendRequest(ctx, url.Reset, resetRequest, nil); err != nil {
			log.Printf("error reset request: %v", err)
		}
	}

	/**/
	return nil
}

func (s *BotService) sendRequest(ctx context.Context, url string, data interface{}, result interface{}) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("error marshalling: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("error do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server return status: %d", resp.StatusCode)
	}

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("error processing data: %w", err)
		}
	}

	return nil
}

func (s *BotService) sendGetRequest(ctx context.Context, url string, result interface{}) error {

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("error do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server return status: %d", resp.StatusCode)
	}

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("error processing data: %w", err)
		}
	}

	return nil
}

func (s *BotService) handleError(method string, err error, customErr error) error {
	log.Printf("%s: %v", method, err)
	return customErr
}
