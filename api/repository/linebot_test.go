package repository

import (
	"testing"

	"github.com/line/line-bot-sdk-go/linebot"
)

func TestGetLineTextEvents(t *testing.T) {
	source := &linebot.EventSource{UserID: "u1"}
	got := GetLineTextEvents([]*linebot.Event{
		{Type: linebot.EventTypeFollow, Source: source},
		{Type: linebot.EventTypeMessage, Source: source, Message: &linebot.TextMessage{Text: "卵"}},
		{Type: linebot.EventTypeMessage, Source: source, Message: &linebot.StickerMessage{}},
		{Type: linebot.EventTypeMessage, Source: source, Message: &linebot.TextMessage{Text: "米"}},
	})
	if len(got) != 2 || got[0].Msg.Msg != "卵" || got[1].Msg.Msg != "米" {
		t.Fatalf("GetLineTextEvents() = %+v", got)
	}
}
