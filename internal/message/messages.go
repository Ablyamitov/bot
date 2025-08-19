package message

const (
	CatalogTitleMessage        = "Каталог событий"
	AllCategoriesButtonMessage = "Все события"
	AllEventCategory           = "all"
)

const (
	ErrUserNotRegistered                  = "Вы ещё не зарегистрировались в боте. Чтобы начать пользоваться ботом введите команду /start."
	SpecifyChatNameMessage                = "Пожалуйста, вместе с командой укажите название чата или ссылку на чат в формате: /add_chat @имя_чата или /add_chat https://t.me/имя_чата. Имя или ссылку Вы можете найти в настройках чата."
	AddChatIncorrectChatNameFormatMessage = "Некорректный формат имени чата. Используйте /add_chat @имя_чата или /add_chat https://t.me/имя_чата. " +
		"Имя или ссылку Вы можете найти в настройках чата."
	AddChatNonExistentChatNameMessage = "Некорректное имя чата, возможно, чата не существует. " +
		"Имя или ссылку чата Вы можете найти в настройках чата."
	ErrAddChatMessage = "Не удалось добавить чат, пожалуйста, попробуйте позже."

	AtLeastFourCharactersMessage = "Название чата должно содержать не менее четырех символов"
	ChatAlreadyExistMessage      = "Вы уже добавили этот чат"

	ChatSuccessfullyAddedMessage = "Вы успешно добавили чат: "
	AddChatFriendlyMessage       = "Теперь я буду отслеживать события в этом чате. " +
		"Используйте команду /events и выберите категорию, чтобы посмотреть доступные события или команду /chats, " +
		"чтобы посмотреть ваши добавленные чаты"
)

// /delete_chat message
const (
	DeleteChatIncorrectChatNameFormatMessage = "Некорректный формат имени чата. Используйте /delete_chat @имя_чата или /delete_chat https://t.me/имя_чата. " +
		"Чтобы вывести список всех доступных для удаления чатов, введите /delete_chat."
	ErrorGettingChatsListMessage = "Не удалось получить список ваших чатов для удаления. Пожалуйста, попробуйте ещё раз."
	NoAddedChatsMessage          = "У вас ещё нет добавленных чатов. Вы можете добавить свой первый чат с помощью команды /add_chat"
	SelectChatToDeleteMessage    = "Выберите чат, который хотите удалить из отслеживаемых:"
)

// /events message
const (
	GetEventsChatIncorrectChatNameFormatMessage = "Некорректный формат имени чата. Используйте /events @имя_чата или /events https://t.me/имя_чата. " +
		"Чтобы вывести все события, введите /events."
	ErrorGettingEventsCategoriesList = "Не удалось получить список категорий событий. Пожалуйста, попробуйте ещё раз."
	SelectCategoryMessage            = "Теперь выберите категорию, которая вас интересует. " +
		"Либо нажмите 'Все события', чтобы просмотреть все доступные события."
	ErrorChatNotAddedMessage = "Вы ещё не добавили этот чат в отслеживаемый список."
)

// /chats message
const (
	ErrorGettingChats           = "Не удалось получить список ваших чатов"
	HaveNotAddedAnyChatsMessage = "Вы ещё не добавили ни одного чата. Чтобы добавить чат, Вы можете использовать команду /add_chat"
	ChatsFriendlyMessage        = "Вы можете использовать команду /events, чтобы посмотреть события в этих чатах."
)

// /start message
const (
	ErrorAddingUserMessage        = "Не удалось начать работу с ботом. Пожалуйста, попробуйте ещё раз."
	AlreadyRegisteredMessage      = "Вы уже зарегистрированы! Используйте команду /add_chat, чтобы добавить новый чат или канал."
	SuccessfullyRegisteredMessage = "Вы успешно зарегистрировались!"
	StartFriendlyMessage          = `Привет! Я ваш новый Telegram-бот, который поможет вам следить за событиями. С помощью меня Вы можете:
									1. Добавить либо удалить чат для отслеживания с помощью команды /add_chat и /delete_chat.
									2. Просмотреть список добавленных чатов с помощью команды /chats.
									3. Выбрать интересующую категорию чата и просмотреть список событий с помощью команды /events.
									Начнем с добавления чатов для отслеживания. Используйте команду /add_chat, чтобы добавить новый чат или канал.`
)

// /reset message
const (
	AlreadyResetedMessage    = "Бот уже сброшен. Чтобы начать пользоваться ботом, введи /start"
	ErrorResetingBotMessage  = "Не удалось сбросить бота, попробуйте ещё раз"
	SuccessfullyResetMessage = "Вы успешно сбросили бота! Чтобы начать пользоваться ботом, введи /start"
)

// /delete_chat callback message
const (
	ErrorDeletingChatMessage = "Не удалось удалить чат."
	ErrorGettingChatMessage  = "В ваших добавленных чатах уже нет данного чата."
)

// ErrGettingEventsList CallbackEvent message
const (
	ErrGettingEventsList = "Не удалось получить события. Пожалуйста, попробуйте ещё раз."
)

// CallbackEventCategory message
const (
	NoEventsYet                      = "Пока что у вас нет доступных событий"
	NoEventsByCategoryYet            = "Пока что у вас нет доступных событий по категории"
	AllCurrentEvents                 = "Вот события, которые удалось найти *по всем категориям*"
	AllCurrentEventsByCategory       = "Вот события, которые удалось найти по категории"
	AllCurrentEventsBySingleCategory = "Вот события, которые удалось найти"
	EventsClue                       = "Вы также можете отфильтровать события с помощью кнопок ниже"
)

// CallbackFilteredEventCategory message
const (
	AllCurrentFilteredEvents           = "Вот отфильтрованные события"
	AllCurrentFilteredEventsByCategory = "Вот отфильтрованные события по категории"
)

// CallbackFilteredChatEvents message
const (
	AllCurrentFilteredEventsByChat = "Вот отфильтрованные события в чате"
	AllCurrentEventsByChat         = "Вот события, которые удалось найти в чате"
	NoEventsByChatYet              = "Пока что у вас нет доступных событий в чате"
)

const (
	ErrGettingCatalog = "Не удалось получить каталог. Пожалуйста, попробуйте ещё раз."
)

const (
	ErrorGettingEventsListMessage = "Не удалось получить список событий."
	ErrorProcessingDataMessage    = "Ошибка обработки данных."
)

const (
	SelectDateMessage    = "Выберите дату для просмотра события в этот день:"
	NoEventsByDay        = "Нет событий на "
	ErrorGettingCalendar = "Не удалось отобразить календарь. Пожалуйста, попробуйте ещё раз."
)

const (
	EmailNotConfiguredYetMessage = "Вы ещё не настроили email уведомления. Чтобы настроить уведомления, используйте /email_settings."
	ErrToChangeEmailNotification = "Ошибка при изменении настроек уведомлений."
)
