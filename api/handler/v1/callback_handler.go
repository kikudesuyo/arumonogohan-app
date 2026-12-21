package v1

import (
	"log"
	"net/http"
	"strings"

	"github.com/kikudesuyo/arumonogohan-app/api/repository"
	"github.com/kikudesuyo/arumonogohan-app/api/service"
	"github.com/line/line-bot-sdk-go/linebot"
)

const errorReply = "ごめんなさい、うまく処理できませんでした🙏\nもう一度お試しください。"

var chatSessions = repository.NewInMemoryChatSessionRepository()

func HandleLinebotCallback(w http.ResponseWriter, r *http.Request) {
	if !strings.Contains(r.Header.Get("User-Agent"), "LineBotWebhook") {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	bot, err := repository.NewLineBotClient()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	events, err := repository.ParseLinebotRequest(r, bot)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// LINE's webhook verification and non-text events are valid requests,
	// but there is no message to process or reply to.
	failed := false
	for _, textEvent := range repository.GetLineTextEvents(events) {
		// 返信が他のイベントに飛ばないよう、1 件ずつ処理する。
		target := []*linebot.Event{textEvent.Event}
		if err := service.ProcessLinebotMessage(r.Context(), bot, target, textEvent.Msg, chatSessions); err != nil {
			log.Printf("linebot callback failed: %v", err)
			if replyErr := repository.ReplyMsgToLine(bot, target, errorReply); replyErr != nil {
				log.Printf("failed to send error message: %v", replyErr)
			}
			failed = true
		}
	}
	if failed {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
