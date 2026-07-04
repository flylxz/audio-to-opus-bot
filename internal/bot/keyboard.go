package bot

import (
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"audio-to-opus-bot/internal/converter"
)

func PresetKeyboard(jobID string) tgbotapi.InlineKeyboardMarkup {
	rows := make([][]tgbotapi.InlineKeyboardButton, 0, 1)
	buttons := make([]tgbotapi.InlineKeyboardButton, 0, len(converter.AllPresets()))

	for _, preset := range converter.AllPresets() {
		buttons = append(buttons, tgbotapi.NewInlineKeyboardButtonData(
			preset.Label,
			fmt.Sprintf("c:%s:%s", jobID, preset.ID),
		))
	}

	rows = append(rows, buttons)
	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}
