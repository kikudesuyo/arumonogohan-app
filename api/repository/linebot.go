package repository

import (
	"fmt"
	"net/http"
	"os"

	"github.com/line/line-bot-sdk-go/linebot"
)

type LinebotContext struct {
	Bot    *linebot.Client
	Events []*linebot.Event
}

type LineUserMsg struct {
	UserID string
	Msg    string
}

func NewLineBotClient() (*linebot.Client, error) {
	channelSecret := os.Getenv("LINE_BOT_CHANNEL_SECRET")
	channelToken := os.Getenv("LINE_BOT_CHANNEL_TOKEN")
	if channelSecret == "" || channelToken == "" {
		return nil, fmt.Errorf("LINE_BOT_CHANNEL_SECRET or LINE_BOT_CHANNEL_TOKEN is not set")
	}
	bot, err := linebot.New(
		channelSecret,
		channelToken,
	)
	if err != nil {
		return nil, fmt.Errorf("error creating LINE bot client: %w", err)
	}
	return bot, nil
}

func ParseLinebotRequest(r *http.Request, bot *linebot.Client) ([]*linebot.Event, error) {
	events, err := bot.ParseRequest(r)
	if err != nil {
		return nil, fmt.Errorf("failed to parse request: %w", err)
	}
	return events, nil
}

// LineTextEvent はテキストメッセージのイベントと、そこから取り出した発言者・本文の組。
type LineTextEvent struct {
	Event *linebot.Event
	Msg   LineUserMsg
}

// GetLineTextEvents は events からテキストメッセージだけを取り出す。
func GetLineTextEvents(events []*linebot.Event) []LineTextEvent {
	var result []LineTextEvent
	for _, event := range events {
		if event.Type != linebot.EventTypeMessage || event.Source == nil {
			continue
		}
		if msg, ok := event.Message.(*linebot.TextMessage); ok {
			result = append(result, LineTextEvent{Event: event, Msg: LineUserMsg{UserID: event.Source.UserID, Msg: msg.Text}})
		}
	}
	return result
}

func ReplyMsgToLine(bot *linebot.Client, events []*linebot.Event, msg string) error {
	for _, event := range events {
		if event.Type == linebot.EventTypeMessage {
			_, err := bot.ReplyMessage(
				event.ReplyToken,
				linebot.NewTextMessage(msg),
			).Do()
			if err != nil {
				return fmt.Errorf("error sending reply message: %w", err)
			}
		}
	}
	return nil
}

func PushMsgToLine(bot *linebot.Client, userID, msg string) error {
	if _, err := bot.PushMessage(userID, linebot.NewTextMessage(msg)).Do(); err != nil {
		return fmt.Errorf("error pushing message: %w", err)
	}
	return nil
}
