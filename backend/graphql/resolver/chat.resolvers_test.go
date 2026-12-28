package resolver

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/graphql/model"
	"github.com/james5635/coffee/backend/service"
	"github.com/james5635/coffee/backend/utils"
)

type fakeChatService struct {
	view          service.ChatView
	lastChatID    int64
	lastMessages  []service.ChatMessageInput
	lastTitle     string
	appendErr     error
	deleteErr     error
	deletedChatID int64
}

func (f *fakeChatService) CreateChat(_ context.Context, _ *string) (service.ChatView, error) {
	return f.view, nil
}

func (f *fakeChatService) ListChats(_ context.Context, _, _ int32) ([]db.Chat, error) {
	return []db.Chat{f.view.Chat}, nil
}

func (f *fakeChatService) GetChat(_ context.Context, id int64) (service.ChatView, error) {
	if id != f.view.Chat.ID {
		return service.ChatView{}, service.ErrNotFound
	}
	return f.view, nil
}

func (f *fakeChatService) AppendMessages(_ context.Context, chatID int64, messages []service.ChatMessageInput) (service.ChatView, error) {
	f.lastChatID = chatID
	f.lastMessages = messages
	if f.appendErr != nil {
		return service.ChatView{}, f.appendErr
	}
	return f.view, nil
}

func (f *fakeChatService) RenameChat(_ context.Context, id int64, title string) (db.Chat, error) {
	f.lastChatID = id
	f.lastTitle = title
	chat := f.view.Chat
	chat.Title = title
	return chat, nil
}

func (f *fakeChatService) DeleteChat(_ context.Context, id int64) error {
	f.deletedChatID = id
	return f.deleteErr
}

// Covers BR-GEN-10: chat and message IDs are opaque tokens in both directions.
func TestChatResolverUsesOpaqueIDs(t *testing.T) {
	now := time.Now().UTC()
	view := service.ChatView{
		Chat: db.Chat{ID: 42, UserID: 1, Title: "Morning", CreatedAt: now, UpdatedAt: now},
		Messages: []db.ChatMessage{{
			ID:        7,
			ChatID:    42,
			Role:      "user",
			Parts:     json.RawMessage(`[{"type":"text","text":"Hello"}]`),
			CreatedAt: now,
		}},
	}
	svc := &fakeChatService{view: view}
	r := &Resolver{ChatService: svc}
	ctx := context.Background()

	got, err := (&queryResolver{r}).Chat(ctx, utils.EncodeID(42))
	if err != nil {
		t.Fatalf("Chat resolver: %v", err)
	}
	if got.ID != utils.EncodeID(42) || got.Messages[0].ID != utils.EncodeID(7) {
		t.Fatalf("expected opaque IDs, got chat=%q message=%q", got.ID, got.Messages[0].ID)
	}
	if len(got.Messages[0].Parts) != 1 {
		t.Fatalf("message parts: %+v", got.Messages[0].Parts)
	}
	part, ok := got.Messages[0].Parts[0].(map[string]any)
	if !ok || part["text"] != "Hello" {
		t.Fatalf("message part: %+v", got.Messages[0].Parts[0])
	}

	_, err = (&mutationResolver{r}).AppendChatMessages(ctx, utils.EncodeID(42), []*model.ChatMessageInput{
		{Role: "user", Parts: model.JSON{map[string]any{"type": "text", "text": "Hi"}}},
	})
	if err != nil {
		t.Fatalf("AppendChatMessages resolver: %v", err)
	}
	if svc.lastChatID != 42 || len(svc.lastMessages) != 1 || svc.lastMessages[0].Role != "user" {
		t.Fatalf("decoded append payload: chatID=%d messages=%+v", svc.lastChatID, svc.lastMessages)
	}

	if _, err := (&mutationResolver{r}).DeleteChat(ctx, "not-an-id"); err == nil {
		t.Fatalf("invalid opaque ID should fail")
	}
	svc.deleteErr = service.ErrForbidden
	if _, err := (&mutationResolver{r}).DeleteChat(ctx, utils.EncodeID(42)); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("DeleteChat error propagation: got %v", err)
	}
	if svc.deletedChatID != 42 {
		t.Fatalf("DeleteChat decoded ID: got %d, want 42", svc.deletedChatID)
	}
}
