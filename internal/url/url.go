package url

const (
	BaseURL          = "http://localhost:8080"
	AddChat          = BaseURL + "/api/add/chat"
	Categories       = BaseURL + "/api/categories"
	Chats            = BaseURL + "/api/chats"
	Events           = BaseURL + "/api/events"
	FilterEvents     = BaseURL + "/api/events/filter"
	ChatEvents       = BaseURL + "/api/chat/events"
	FilterChatEvents = BaseURL + "/api/chat/events/filter"
	Catalog          = BaseURL + "/api/catalog"
	FilterCatalog    = BaseURL + "/api/catalog/filter"
	ModeCatalog      = BaseURL + "/api/catalog/mode"
	SendMail         = BaseURL + "/api/mail"
	Reset            = BaseURL + "/api/reset"
)
