package notifier

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	// Добавлено для использования time.Time из sql.NullTime
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/merlex/rental-ad-parser/internal/model"
)

// TelegramNotifier sends notifications to a Telegram channel.
type TelegramNotifier struct {
	bot       *tgbotapi.BotAPI
	channelID int64
}

// NewTelegramNotifier creates a new TelegramNotifier instance.
func NewTelegramNotifier(token string, channelIDStr string) (*TelegramNotifier, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("failed to create Telegram bot: %w", err)
	}

	channelID, err := strconv.ParseInt(channelIDStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid Telegram channel ID: %w", err)
	}

	log.Printf("Authorized on account %s", bot.Self.UserName)

	return &TelegramNotifier{
		bot:       bot,
		channelID: channelID,
	}, nil
}

// SendAds sends a list of rental ads to the configured Telegram channel.
func (tn *TelegramNotifier) SendAds(ads []model.Ad) error {
	if len(ads) == 0 {
		log.Println("No ads to send to Telegram.")
		return nil
	}

	for _, ad := range ads {
		messageText := formatAdMessage(ad)
		msg := tgbotapi.NewMessage(tn.channelID, messageText)
		msg.ParseMode = tgbotapi.ModeMarkdownV2 // Use MarkdownV2 for rich formatting
		msg.DisableWebPagePreview = false       // Allow link previews

		_, err := tn.bot.Send(msg)
		if err != nil {
			log.Printf("Failed to send Telegram message for ad %s: %v", ad.Title, err)
			// Continue with other ads even if one fails
		} else {
			log.Printf("Successfully sent Telegram message for ad: %s", ad.Title)
		}
	}
	return nil
}

// formatAdMessage formats a single Ad into a MarkdownV2 string for Telegram.
func formatAdMessage(ad model.Ad) string {
	var sb strings.Builder

	// Escape MarkdownV2 special characters
	escape := func(text string) string {
		replacer := strings.NewReplacer(
			"_", "\\_",
			"*", "\\*",
			"[", "\\[",
			"]", "\\]",
			"(", "\\(",
			")", "\\)",
			"~", "\\~",
			"`", "\\`",
			">", "\\>",
			"#", "\\#",
			"+", "\\+",
			"-", "\\-",
			"=", "\\=",
			"|", "\\|",
			"{", "\\{",
			"}", "\\}",
			".", "\\.",
			"!", "\\!",
		)
		return replacer.Replace(text)
	}

	sb.WriteString(fmt.Sprintf("*%s*\n", escape(ad.Title)))
	sb.WriteString(fmt.Sprintf("Цена: %d\n", ad.Price))
	sb.WriteString(fmt.Sprintf("Адрес: %s\n", escape(ad.Address)))
	sb.WriteString(fmt.Sprintf("Площадь: %d\n", ad.Square)) // Используем getString для sql.NullString
	sb.WriteString(fmt.Sprintf("Этаж: %d\n", ad.Floor))
	sb.WriteString(fmt.Sprintf("Ссылка: %s\n", escape(ad.Link)))

	return sb.String()
}

// truncateString truncates a string to a specified length, adding "..." if truncated.
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
