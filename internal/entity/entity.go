package entity

type User struct {
	ID         int    `db:"id" json:"id"`
	UserChatID int    `db:"user_chat_id" json:"user_chat_id"`
	Username   string `db:"username" json:"username"`
}

type Chat struct {
	ID     int    `db:"id" json:"id"`
	Name   string `db:"username" json:"name"`
	UserID int    `db:"user_id" json:"user_id"`
}
