package repository

import (
	"log"

	entity "github.com/Ablyamitov/bot/internal/entity"
	"github.com/jmoiron/sqlx"
)

type UserRepository interface {
	GetUserByUserChatID(UserChatID int) (*entity.User, error)
	AddUser(UserChatID int, Username string) error
	GetUsers() ([]entity.User, error)
	ExistByUserChatID(UserChatID int) (bool, error)
	DeleteByUserChatID(UserChatID int) error
}

type userRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) ExistByUserChatID(UserChatID int) (bool, error) {
	existingUser := entity.User{}
	checkQuery := `
		SELECT id FROM users 
		WHERE user_chat_id = $1
	`

	err := r.db.QueryRow(checkQuery, UserChatID).Scan(&existingUser.ID)
	if err != nil {
		return false, nil
	}
	if existingUser.ID == 0 {
		return false, nil
	}
	return true, nil
}

func (r *userRepository) DeleteByUserChatID(UserChatID int) error {
	deleteQuery := `
		DELETE FROM users 
		WHERE user_chat_id = $1
	`
	_, err := r.db.Exec(deleteQuery, UserChatID)
	if err != nil {
		return err
	}
	return nil
}
func (r *userRepository) GetUserByUserChatID(UserChatID int) (*entity.User, error) {
	existingUser := new(entity.User)
	checkQuery := `
		SELECT id FROM users 
		WHERE user_chat_id = $1
	`

	err := r.db.QueryRow(checkQuery, UserChatID).Scan(&existingUser.ID)
	return existingUser, err
}

func (r *userRepository) AddUser(UserChatID int, Username string) error {
	query := `
		INSERT INTO users (user_chat_id, username)
		VALUES ($1, $2)
	`
	if _, err := r.db.Exec(query, UserChatID, Username); err != nil {
		log.Printf("Ошибка сохранения пользователя в БД: %v", err)
		return err
	}
	return nil
}

func (r *userRepository) GetUsers() ([]entity.User, error) {
	query := `SELECT user_chat_id, username
	FROM users
`
	rows, err := r.db.Query(query)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users = make([]entity.User, 0)
	for rows.Next() {
		var user entity.User
		if err := rows.Scan(&user.UserChatID, &user.Username); err != nil {
			log.Printf("Не удалось извлечь пользователя %v", err)
			continue
		}
		users = append(users, user)
	}
	return users, nil
}
