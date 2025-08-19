package boterror

import "errors"

var ErrNoRegistered = errors.New("user not registered")

var (
	ErrSending             = errors.New("error sending message")
	ErrInvalidCallbackData = errors.New("invalid callback data format")
)

var (
	ErrResetingBot    = errors.New("error reseting bot")
	ErrAlreadyReseted = errors.New("bot already reseted")
)

var (
	ErrChatAlreadyExist  = errors.New("chat already exist")
	ErrIncorrectChatName = errors.New("incorrect chat name")
	ErrAddingChat        = errors.New("error adding chat")
	ErrChatNotAdded      = errors.New("chat not added")
)

var (
	ErrGettingChatsList = errors.New("error getting chats list")
	ErrNoAddedChats     = errors.New("no added chats")
)

var (
	ErrGettingCategoriesList = errors.New("error getting categories list")
	ErrProcessingData        = errors.New("error processing data")
	ErrNoCategories          = errors.New("no categories")
)

var (
	ErrGettingCatalog = errors.New("error getting catalog")
)

var (
	ErrAlreadyRegistered = errors.New("user already registered")
	ErrAddingUser        = errors.New("error adding user")
)

var (
	ErrGettingEvents = errors.New("error getting events list")
	ErrNoEvents      = errors.New("no events")
)

var (
	ErrDeletingChat = errors.New("error deleting chat")
	ErrChatNotExist = errors.New("chat not exist")
)
