package command

// incoming message command
const (
	Start              = "start"
	AddChat            = "add_chat"
	DeleteChat         = "delete_chat"
	Events             = "events"
	Chats              = "chats"
	ShowCatalog        = "show_catalog"
	Reset              = "reset"
	Calendar           = "calendar"
	SendMail           = "send_mail"
	ToggleNotification = "toggle_notification"
	EmailSettings      = "email_settings"
)

// callback query command
const (
	CallbackEventCategory   = "category:"
	CallbackEventFilter     = "filter:"
	CallbackChatEventFilter = "filter-chat-events:"
	CallbackFilterCatalog   = "filter-catalog"
	CallbackModeCatalog     = "mode"
	CallbackDelete          = "delete:"
	CallbackCalendarMonth   = "month:"
	CallbackCalendarDay     = "day:"
)
