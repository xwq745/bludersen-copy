package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	_ "github.com/joho/godotenv/autoload"
	"github.com/mishakrpv/blundersen/pkg/config"
	"github.com/mishakrpv/blundersen/pkg/handler/callback/lang"
	"github.com/mishakrpv/blundersen/pkg/handler/callback/notation"
	pmessage "github.com/mishakrpv/blundersen/pkg/handler/message"
	"github.com/mishakrpv/blundersen/pkg/handler/message/command/cancel"
	"github.com/mishakrpv/blundersen/pkg/handler/message/command/daily"
	"github.com/mishakrpv/blundersen/pkg/handler/message/command/help"
	"github.com/mishakrpv/blundersen/pkg/handler/message/command/next"
	"github.com/mishakrpv/blundersen/pkg/handler/message/command/preferences"
	"github.com/mishakrpv/blundersen/pkg/handler/message/command/profile"
	"github.com/mishakrpv/blundersen/pkg/handler/message/command/resend"
	"github.com/mishakrpv/blundersen/pkg/handler/message/command/solution"
	"github.com/mishakrpv/blundersen/pkg/handler/message/command/start"
	"github.com/mishakrpv/blundersen/pkg/logging"
	"github.com/mishakrpv/blundersen/pkg/version"
	"github.com/rs/zerolog/log"
)

func main() {
	ctx := context.Background()
	if err := run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	_, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	logConfig := config.Log{
		Level:      "DEBUG",
		FilePath:   "",
		MaxSize:    1024,
		MaxAge:     3,
		MaxBackups: 1,
		Compress:   false,
	}

	err := logging.SetupLogger(&logConfig)
	if err != nil {
		return fmt.Errorf("could not setup logger: %w", err)
	}

	log.Info().Str("version", version.Version).
		Msgf("Blundersen version %s built on %s started on %s", version.Version, version.BuildDate, version.StartDate)

	token := os.Getenv("TELEGRAM_API_TOKEN")

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return fmt.Errorf("failed to create bot: %w", err)
	}

	bot.Debug = true

	updateConfig := tgbotapi.NewUpdate(0)

	updateConfig.Timeout = 30

	updates := bot.GetUpdatesChan(updateConfig)

	for update := range updates {
		if update.Message != nil {
			log.Info().Msgf("Received message from %s: %s", update.Message.From.UserName, update.Message.Text)

			err = handleMessage(bot, update.Message)
			if err != nil {
				log.Error().Err(err).Msgf("An error occurred handling message")
			}
		} else if update.CallbackQuery != nil {
			log.Info().Msgf("Received callback query from %s: %s", update.CallbackQuery.From.UserName, update.CallbackQuery.Data)

			err = handleCallbackQuery(bot, update.CallbackQuery)
			if err != nil {
				log.Error().Err(err).Msgf("An error occurred handling callback query")
			}
		}
	}

	return nil
}

func handleMessage(bot *tgbotapi.BotAPI, message *tgbotapi.Message) error {
	if message.IsCommand() {
		switch message.Command() {
		case "start":
			return start.Handle(bot, message)
		case "daily":
			return daily.Handle(bot, message)
		case "next":
			return next.Handle(bot, message)
		case "profile":
			return profile.Handle(bot, message)
		case "resend":
			return resend.Handle(bot, message)
		case "cancel":
			return cancel.Handle(bot, message)
		case "preferences":
			return preferences.Handle(bot, message)
		case "show_solution":
			return solution.Handle(bot, message)
		case "help":
			return help.Handle(bot, message)
		}
	} else {
		return pmessage.Handle(bot, message)
	}

	return nil
}

func handleCallbackQuery(bot *tgbotapi.BotAPI, callbackQuery *tgbotapi.CallbackQuery) error {
	data := callbackQuery.Data

	switch data {
	case "notation":
		return notation.Handle(bot, callbackQuery)
	case "piece_summary":
		return notation.HandleSet(bot, callbackQuery, data)
	case "move_order":
		return notation.HandleSet(bot, callbackQuery, data)
	case "lang":
		return lang.Handle(bot, callbackQuery)
	case "en_us":
		return lang.HandleSet(bot, callbackQuery, data)
	case "ru_ru":
		return lang.HandleSet(bot, callbackQuery, data)
	}

	return nil
}
