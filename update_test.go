package tgbotapi

import "testing"

func TestUpdateFromChatInlineCallback(t *testing.T) {
	update := Update{CallbackQuery: &CallbackQuery{ID: "1", InlineMessageID: "abc"}}
	if chat := update.FromChat(); chat != nil {
		t.Fatalf("expected nil chat for inline callback, got %v", chat)
	}

	update = Update{CallbackQuery: &CallbackQuery{ID: "2", Message: &Message{Chat: &Chat{ID: 42}}}}
	if chat := update.FromChat(); chat == nil || chat.ID != 42 {
		t.Fatalf("expected chat 42, got %v", chat)
	}
}
