package repository

import (
	"log"

	"github.com/Ablyamitov/bot/internal/entity"
	"github.com/jmoiron/sqlx"
)

type ChatRepository interface {
	GetChatByUserIDAndName(UserID int, Name string) (*entity.Chat, error)
	GetChats() ([]entity.Chat, error)
	GetChatsByUserID(UserID int) ([]entity.Chat, error)
	AddChat(UserID int, Name string) error
	DeleteChatByName(chatName string, userID int) error
	CountChatOwners(chatName string) (int, error)
}

type chatRepository struct {
	db *sqlx.DB
}

func NewChatRepository(db *sqlx.DB) ChatRepository {
	return &chatRepository{db: db}
}
func (r *chatRepository) GetChatByUserIDAndName(UserID int, Name string) (*entity.Chat, error) {
	existingChat := new(entity.Chat)
	query := `
		SELECT id, name FROM chats 
		WHERE user_id = $1 AND name = $2
	`

	err := r.db.QueryRow(query, UserID, Name).Scan(&existingChat.ID, &existingChat.Name)
	if err != nil {
		return nil, err
	}
	return existingChat, nil
}

func (r *chatRepository) GetChats() ([]entity.Chat, error) {
	var chats []entity.Chat

	rows, err := r.db.Query("SELECT name, user_id FROM chats")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var ch entity.Chat
		if err := rows.Scan(&ch.Name, &ch.UserID); err != nil {
			log.Printf("Не удалось извлечь чат: %v", err)
			continue
		}
		chats = append(chats, ch)
	}
	return chats, nil
}

func (r *chatRepository) GetChatsByUserID(UserID int) ([]entity.Chat, error) {
	var chats []entity.Chat

	rows, err := r.db.Query("SELECT name, user_id FROM chats WHERE user_id = $1", UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var ch entity.Chat
		if err := rows.Scan(&ch.Name, &ch.UserID); err != nil {
			log.Printf("Не удалось извлечь чат: %v", err)
			continue
		}
		chats = append(chats, ch)
	}
	return chats, nil
}

func (r *chatRepository) AddChat(UserID int, Name string) error {
	query := `
		INSERT INTO chats (user_id, name)
		VALUES ($1, $2)
	`
	if _, err := r.db.Exec(query, UserID, Name); err != nil {
		log.Printf("Ошибка сохранения чата в БД: %v", err)
		return err
	}
	return nil
}

func (r *chatRepository) DeleteChatByName(chatName string, userID int) error {
	query := `
        DELETE FROM chats
        WHERE name = $1 AND user_id = $2
    `
	_, err := r.db.Exec(query, chatName, userID)
	if err != nil {
		log.Printf("Ошибка удаления чата из БД: %v", err)
		return err
	}
	return nil
}

func (r *chatRepository) CountChatOwners(chatName string) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM chats WHERE name = $1`
	err := r.db.Get(&count, query, chatName)
	return count, err
}
