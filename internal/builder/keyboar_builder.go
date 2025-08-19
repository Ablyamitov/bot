package builder

import (
	"fmt"
	"time"

	"github.com/Ablyamitov/bot/internal/dto"
	"github.com/Ablyamitov/bot/internal/layout"
	"github.com/Ablyamitov/bot/internal/message/filter"
	"github.com/Ablyamitov/bot/internal/message/mode"
	tgbotapi "github.com/Ablyamitov/telegram-bot-api/v5"
)

type KeyboardBuilder interface {
	BuildKeyboard() tgbotapi.InlineKeyboardMarkup
}

type EventsKeyboardBuilder struct {
	category string
}

type ChatEventsKeyboardBuilder struct {
	chatName string
}

type CatalogKeyboardBuilder struct {
	mode                      mode.ButtonData
	changeMode                mode.ButtonData
	timeFilter                string
	includeFilterInModeButton bool
}

type CalendarKeyboardBuilder struct {
	year   int
	month  time.Month
	events map[string][]dto.Event
}

func NewEventsKeyboardBuilder(category string) KeyboardBuilder {
	return &EventsKeyboardBuilder{category: category}
}

func NewChatEventsKeyboardBuilder(chatName string) KeyboardBuilder {
	return &ChatEventsKeyboardBuilder{chatName: chatName}
}

func NewCatalogKeyboardBuilder(mode mode.ButtonData, changeMode mode.ButtonData, timeFilter string, includeFilterInModeButton bool) KeyboardBuilder {
	return &CatalogKeyboardBuilder{
		mode:                      mode,
		changeMode:                changeMode,
		timeFilter:                timeFilter,
		includeFilterInModeButton: includeFilterInModeButton,
	}
}

func NewCalendarKeyboardBuilder(year int, month time.Month, events map[string][]dto.Event) KeyboardBuilder {
	return &CalendarKeyboardBuilder{
		year:   year,
		month:  month,
		events: events,
	}
}
func (b *EventsKeyboardBuilder) BuildKeyboard() tgbotapi.InlineKeyboardMarkup {
	filterPrefix := "filter"
	dayButtonData := fmt.Sprintf("%s:%s:%s", filterPrefix, b.category, filter.DAY_DATA)
	threeDaysButtonData := fmt.Sprintf("%s:%s:%s", filterPrefix, b.category, filter.THREE_DAYS_DATA)
	weekButtonData := fmt.Sprintf("%s:%s:%s", filterPrefix, b.category, filter.WEEK_DATA)
	monthButtonData := fmt.Sprintf("%s:%s:%s", filterPrefix, b.category, filter.MONTH_DATA)
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(filter.DAY, dayButtonData),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(filter.THREE_DAYS, threeDaysButtonData),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(filter.WEEK, weekButtonData),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(filter.MONTH, monthButtonData),
		),
	)
}

func (b *ChatEventsKeyboardBuilder) BuildKeyboard() tgbotapi.InlineKeyboardMarkup {
	filterPrefix := "filter-chat-events"
	dayButtonData := fmt.Sprintf("%s:%s:%s", filterPrefix, b.chatName, filter.DAY_DATA)
	threeDaysButtonData := fmt.Sprintf("%s:%s:%s", filterPrefix, b.chatName, filter.THREE_DAYS_DATA)
	weekButtonData := fmt.Sprintf("%s:%s:%s", filterPrefix, b.chatName, filter.WEEK_DATA)
	monthButtonData := fmt.Sprintf("%s:%s:%s", filterPrefix, b.chatName, filter.MONTH_DATA)
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(filter.DAY, dayButtonData),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(filter.THREE_DAYS, threeDaysButtonData),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(filter.WEEK, weekButtonData),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(filter.MONTH, monthButtonData),
		),
	)
}

func (b *CatalogKeyboardBuilder) BuildKeyboard() tgbotapi.InlineKeyboardMarkup {
	sticker := "✅"
	if b.mode == mode.OFF {
		sticker = "❌"
	}

	filterPrefix := "filter-catalog"

	modeButtonData := fmt.Sprintf("mode:%s", b.changeMode)
	if b.includeFilterInModeButton && b.timeFilter != "" {
		modeButtonData = fmt.Sprintf("mode:%s:%s:%s", b.changeMode, filterPrefix, b.timeFilter)
	}
	dayButtonData := fmt.Sprintf("%s:%s:%s", filterPrefix, filter.DAY_DATA, b.mode)
	threeDaysButtonData := fmt.Sprintf("%s:%s:%s", filterPrefix, filter.THREE_DAYS_DATA, b.mode)
	weekButtonData := fmt.Sprintf("%s:%s:%s", filterPrefix, filter.WEEK_DATA, b.mode)
	monthButtonData := fmt.Sprintf("%s:%s:%s", filterPrefix, filter.MONTH_DATA, b.mode)

	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(filter.DAY, dayButtonData),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(filter.THREE_DAYS, threeDaysButtonData),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(filter.WEEK, weekButtonData),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(filter.MONTH, monthButtonData),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(fmt.Sprintf("%s %s", mode.DISPLAY_CHANNELS, sticker), modeButtonData),
		),
	)
}

func (b *CalendarKeyboardBuilder) BuildKeyboard() tgbotapi.InlineKeyboardMarkup {
	var months = []string{
		"", "Январь", "Февраль", "Март", "Апрель", "Май", "Июнь",
		"Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь",
	}
	//var dayStickers = []string{
	//	"⓿", "➊", "❷", "❸", "➍", "➎", "➏", "➐", "➑", "➒",
	//}

	//streamSticker := "📌"
	streamSticker := "☆"

	firstDay := time.Date(b.year, b.month, 1, 0, 0, 0, 0, time.UTC)
	lastDay := firstDay.AddDate(0, 1, -1)

	var rows [][]tgbotapi.InlineKeyboardButton
	var weekRow []tgbotapi.InlineKeyboardButton

	navRow := tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData(fmt.Sprintf("%s %d", months[b.month], b.year), "noop"),
		tgbotapi.NewInlineKeyboardButtonData("▶️", fmt.Sprintf("month:%d:%d", b.year, b.month+1)),
	)
	if b.month != time.Now().Month() {
		navRow = tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("◀️", fmt.Sprintf("month:%d:%d", b.year, b.month-1)),
			tgbotapi.NewInlineKeyboardButtonData(fmt.Sprintf("%s %d", months[b.month], b.year), "noop"),
			tgbotapi.NewInlineKeyboardButtonData("▶️", fmt.Sprintf("month:%d:%d", b.year, b.month+1)),
		)
	}

	rows = append(rows, navRow)

	daysRow := tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("Пн", "noop"),
		tgbotapi.NewInlineKeyboardButtonData("Вт", "noop"),
		tgbotapi.NewInlineKeyboardButtonData("Ср", "noop"),
		tgbotapi.NewInlineKeyboardButtonData("Чт", "noop"),
		tgbotapi.NewInlineKeyboardButtonData("Пт", "noop"),
		tgbotapi.NewInlineKeyboardButtonData("Сб", "noop"),
		tgbotapi.NewInlineKeyboardButtonData("Вс", "noop"),
	)
	rows = append(rows, daysRow)

	weekdayOffset := (int(firstDay.Weekday()) + 6) % 7
	for i := 0; i < weekdayOffset; i++ {
		weekRow = append(weekRow, tgbotapi.NewInlineKeyboardButtonData(" ", "noop"))
	}

	for day := 1; day <= lastDay.Day(); day++ {
		date := firstDay.AddDate(0, 0, day-1).Format(layout.DateFormat)
		label := fmt.Sprintf("%2d", day)
		callbackData := fmt.Sprintf("day:%s", date)

		today := time.Now()
		isToday := day == today.Day() && b.month == today.Month() && b.year == today.Year()

		//if firstDay.AddDate(0, 0, day-1).Before(today) && !isToday {
		//	callbackData = "noop"
		//	label = "❌"
		//}

		if isToday {
			label = fmt.Sprintf("[%d]", day)
			//for _, digit := range fmt.Sprintf("%d", day) {
			//	label += dayStickers[digit-'0']
			//
			//}
		}

		if _, exists := b.events[date]; exists {
			label = streamSticker + label
		}

		weekRow = append(weekRow, tgbotapi.NewInlineKeyboardButtonData(label, callbackData))

		if len(weekRow) == 7 {
			rows = append(rows, weekRow)
			weekRow = []tgbotapi.InlineKeyboardButton{}
		}
	}

	if len(weekRow) > 0 && len(weekRow) < 7 {
		remaining := 7 - len(weekRow)
		for i := 0; i < remaining; i++ {
			weekRow = append(weekRow, tgbotapi.NewInlineKeyboardButtonData(" ", "noop"))
		}
		rows = append(rows, weekRow)
	}

	rows = append(rows, tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("Сегодня", fmt.Sprintf("day:%s", time.Now().Format(layout.DateFormat))),
	))

	return tgbotapi.NewInlineKeyboardMarkup(rows...)

}
