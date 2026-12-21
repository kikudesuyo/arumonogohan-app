package entity

import "time"

// ChatSession はユーザーとの対話セッションを表す
type ChatSession struct {
	UserID       string
	MenuCategory string
	State        ChatState
	Timestamp    time.Time
}

// NewChatSession は新しいチャットセッションを作成する
func NewChatSession(userID string) *ChatSession {
	return &ChatSession{
		UserID:    userID,
		State:     StateMenuCategorySelect,
		Timestamp: time.Now(),
	}
}

// sessionTTL を過ぎたセッションは破棄する。
const sessionTTL = 5 * time.Minute

// IsExpired はセッションが期限切れかどうかを判定する
func (cs *ChatSession) IsExpired() bool {
	return time.Since(cs.Timestamp) > sessionTTL
}
