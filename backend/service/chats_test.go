package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
)

type fakeChatStore struct {
	chats    map[int64]db.Chat
	messages map[int64][]db.ChatMessage
	nextChat int64
	nextMsg  int64
}

func newFakeChatStore() *fakeChatStore {
	return &fakeChatStore{
		chats:    map[int64]db.Chat{},
		messages: map[int64][]db.ChatMessage{},
	}
}

func (f *fakeChatStore) CreateChat(_ context.Context, params db.CreateChatParams) (db.Chat, error) {
	f.nextChat++
	now := time.Now().UTC()
	chat := db.Chat{ID: f.nextChat, UserID: params.UserID, Title: params.Title, CreatedAt: now, UpdatedAt: now}
	f.chats[chat.ID] = chat
	return chat, nil
}

func (f *fakeChatStore) GetChatByID(_ context.Context, id int64) (db.Chat, error) {
	chat, ok := f.chats[id]
	if !ok {
		return db.Chat{}, repository.ErrNotFound
	}
	return chat, nil
}

func (f *fakeChatStore) ListChatsByUser(_ context.Context, params db.ListChatsByUserParams) ([]db.Chat, error) {
	result := make([]db.Chat, 0)
	for _, chat := range f.chats {
		if chat.UserID == params.UserID {
			result = append(result, chat)
		}
	}
	// Newest updated_at first, ID descending as tiebreaker.
	for i := 0; i < len(result); i++ {
		for j := i + 1; j < len(result); j++ {
			if result[j].UpdatedAt.After(result[i].UpdatedAt) ||
				(result[j].UpdatedAt.Equal(result[i].UpdatedAt) && result[j].ID > result[i].ID) {
				result[i], result[j] = result[j], result[i]
			}
		}
	}
	start := int(params.Offset)
	if start > len(result) {
		start = len(result)
	}
	end := start + int(params.Limit)
	if end > len(result) {
		end = len(result)
	}
	return result[start:end], nil
}

func (f *fakeChatStore) UpdateChatTitle(_ context.Context, params db.UpdateChatTitleParams) (db.Chat, error) {
	chat, ok := f.chats[params.ID]
	if !ok {
		return db.Chat{}, repository.ErrNotFound
	}
	chat.Title = params.Title
	chat.UpdatedAt = time.Now().UTC()
	f.chats[params.ID] = chat
	return chat, nil
}

func (f *fakeChatStore) TouchChat(_ context.Context, id int64) (db.Chat, error) {
	chat, ok := f.chats[id]
	if !ok {
		return db.Chat{}, repository.ErrNotFound
	}
	chat.UpdatedAt = time.Now().UTC()
	f.chats[id] = chat
	return chat, nil
}

func (f *fakeChatStore) DeleteChat(_ context.Context, id int64) (int64, error) {
	if _, ok := f.chats[id]; !ok {
		return 0, nil
	}
	delete(f.chats, id)
	delete(f.messages, id)
	return 1, nil
}

func (f *fakeChatStore) InsertChatMessage(_ context.Context, params db.InsertChatMessageParams) (db.ChatMessage, error) {
	if _, ok := f.chats[params.ChatID]; !ok {
		return db.ChatMessage{}, repository.ErrNotFound
	}
	f.nextMsg++
	message := db.ChatMessage{
		ID:        f.nextMsg,
		ChatID:    params.ChatID,
		Role:      params.Role,
		Parts:     params.Parts,
		CreatedAt: time.Now().UTC(),
	}
	f.messages[params.ChatID] = append(f.messages[params.ChatID], message)
	return message, nil
}

func (f *fakeChatStore) ListChatMessages(_ context.Context, chatID int64) ([]db.ChatMessage, error) {
	return append([]db.ChatMessage(nil), f.messages[chatID]...), nil
}

func (f *fakeChatStore) CountChatMessages(_ context.Context, chatID int64) (int64, error) {
	return int64(len(f.messages[chatID])), nil
}

func (f *fakeChatStore) WithinChatTx(ctx context.Context, fn func(repository.ChatTx) error) error {
	return fn(f)
}

func messageParts(text string) []any {
	return []any{map[string]any{"type": "text", "text": text}}
}

// Covers BR-CHAT-01: chat queries and mutations fail closed without a principal.
func TestChatOperationsRequireAuthentication(t *testing.T) {
	svc := NewChatService(newFakeChatStore())
	ctx := context.Background()
	title := "Hi"

	if _, err := svc.CreateChat(ctx, &title); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("CreateChat: got %v, want ErrUnauthenticated", err)
	}
	if _, err := svc.ListChats(ctx, 0, 0); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("ListChats: got %v, want ErrUnauthenticated", err)
	}
	if _, err := svc.GetChat(ctx, 1); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("GetChat: got %v, want ErrUnauthenticated", err)
	}
	if _, err := svc.AppendMessages(ctx, 1, []ChatMessageInput{{Role: "user", Parts: messageParts("hi")}}); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("AppendMessages: got %v, want ErrUnauthenticated", err)
	}
	if _, err := svc.RenameChat(ctx, 1, "New"); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("RenameChat: got %v, want ErrUnauthenticated", err)
	}
	if err := svc.DeleteChat(ctx, 1); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("DeleteChat: got %v, want ErrUnauthenticated", err)
	}
}

// Covers BR-CHAT-02: chats are private to their owner, including against admins.
func TestChatsArePrivateToTheirOwner(t *testing.T) {
	store := newFakeChatStore()
	svc := NewChatService(store)
	owner := ctxWithPrincipal(principal(7, []string{"admin"}, nil))
	other := ctxWithPrincipal(principal(8, []string{"admin"}, nil))

	view, err := svc.CreateChat(owner, nil)
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	chatID := view.Chat.ID
	if _, err := svc.GetChat(other, chatID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("GetChat other owner: got %v, want ErrForbidden", err)
	}
	if _, err := svc.AppendMessages(other, chatID, []ChatMessageInput{{Role: "user", Parts: messageParts("hi")}}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("AppendMessages other owner: got %v, want ErrForbidden", err)
	}
	if _, err := svc.RenameChat(other, chatID, "Stolen"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("RenameChat other owner: got %v, want ErrForbidden", err)
	}
	if err := svc.DeleteChat(other, chatID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("DeleteChat other owner: got %v, want ErrForbidden", err)
	}
	ownerChats, err := svc.ListChats(owner, 0, 0)
	if err != nil || len(ownerChats) != 1 {
		t.Fatalf("owner ListChats: chats=%v err=%v", ownerChats, err)
	}
	otherChats, err := svc.ListChats(other, 0, 0)
	if err != nil || len(otherChats) != 0 {
		t.Fatalf("other ListChats: chats=%v err=%v", otherChats, err)
	}
}

// Covers BR-CHAT-03: chat titles are trimmed and bounded to 1..120 characters.
func TestChatTitleValidation(t *testing.T) {
	svc := NewChatService(newFakeChatStore())
	ctx := ctxWithPrincipal(principal(1, []string{"admin"}, nil))

	blank := ""
	if view, err := svc.CreateChat(ctx, &blank); err != nil || view.Chat.Title != DefaultChatTitle {
		t.Fatalf("empty create title: view=%v err=%v", view, err)
	}
	spaced := "  Morning shift  "
	if view, err := svc.CreateChat(ctx, &spaced); err != nil || view.Chat.Title != "Morning shift" {
		t.Fatalf("trim create title: view=%v err=%v", view, err)
	}
	tooLong := strings.Repeat("x", MaxChatTitleLength+1)
	if _, err := svc.CreateChat(ctx, &tooLong); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("too long create title: got %v, want ErrInvalidInput", err)
	}
	if _, err := svc.RenameChat(ctx, 1, "   "); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("blank rename title: got %v, want ErrInvalidInput", err)
	}
	if _, err := svc.RenameChat(ctx, 1, tooLong); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("too long rename title: got %v, want ErrInvalidInput", err)
	}
	renamed, err := svc.RenameChat(ctx, 1, "  Counter notes  ")
	if err != nil || renamed.Title != "Counter notes" {
		t.Fatalf("valid rename: chat=%v err=%v", renamed, err)
	}
}

// Covers BR-CHAT-04: message roles, JSON parts, count and text-size limits.
func TestChatMessageValidation(t *testing.T) {
	store := newFakeChatStore()
	svc := NewChatService(store)
	ctx := ctxWithPrincipal(principal(1, []string{"admin"}, nil))
	view, err := svc.CreateChat(ctx, nil)
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	chatID := view.Chat.ID

	cases := []struct {
		name     string
		messages []ChatMessageInput
	}{
		{"empty batch", nil},
		{"invalid role", []ChatMessageInput{{Role: "root", Parts: messageParts("hi")}}},
		{"empty parts", []ChatMessageInput{{Role: "user", Parts: []any{}}}},
		{"non-object part", []ChatMessageInput{{Role: "user", Parts: []any{"text"}}}},
		{"too many messages", make([]ChatMessageInput, MaxChatAppendMessages+1)},
		{"text over limit", []ChatMessageInput{{Role: "user", Parts: messageParts(strings.Repeat("a", MaxChatAppendText+1))}}},
	}
	for _, tc := range cases {
		if tc.name == "too many messages" {
			for i := range tc.messages {
				tc.messages[i] = ChatMessageInput{Role: "user", Parts: messageParts("hi")}
			}
		}
		if _, err := svc.AppendMessages(ctx, chatID, tc.messages); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%s: got %v, want ErrInvalidInput", tc.name, err)
		}
	}

	for _, role := range []string{"user", "assistant", "system", "tool"} {
		if _, err := svc.AppendMessages(ctx, chatID, []ChatMessageInput{{Role: role, Parts: messageParts("ok")}}); err != nil {
			t.Fatalf("valid role %s: %v", role, err)
		}
	}
	if _, err := svc.AppendMessages(ctx, chatID+99, []ChatMessageInput{{Role: "user", Parts: messageParts("hi")}}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown chat: got %v, want ErrNotFound", err)
	}
}

// Covers BR-CHAT-05: appends keep message order, bump updated_at and bound chat size.
func TestAppendChatMessagesStoreOrderAndTouchUpdatedAt(t *testing.T) {
	store := newFakeChatStore()
	svc := NewChatService(store)
	ctx := ctxWithPrincipal(principal(1, []string{"admin"}, nil))

	first, err := svc.CreateChat(ctx, nil)
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	second, err := svc.CreateChat(ctx, nil)
	if err != nil {
		t.Fatalf("CreateChat 2: %v", err)
	}
	initialUpdated := first.Chat.UpdatedAt
	time.Sleep(time.Millisecond)

	view, err := svc.AppendMessages(ctx, first.Chat.ID, []ChatMessageInput{
		{Role: "user", Parts: messageParts("Hello")},
		{Role: "assistant", Parts: messageParts("Hi there")},
	})
	if err != nil {
		t.Fatalf("AppendMessages: %v", err)
	}
	if len(view.Messages) != 2 || view.Messages[0].Role != "user" || view.Messages[1].Role != "assistant" {
		t.Fatalf("message order: %+v", view.Messages)
	}
	var text string
	if err := json.Unmarshal(view.Messages[0].Parts, &text); err == nil {
		t.Fatalf("parts should remain a JSON array, got string %q", text)
	}
	var parts []map[string]any
	if err := json.Unmarshal(view.Messages[0].Parts, &parts); err != nil || len(parts) != 1 || parts[0]["text"] != "Hello" {
		t.Fatalf("persisted parts: %s err=%v", view.Messages[0].Parts, err)
	}
	if !view.Chat.UpdatedAt.After(initialUpdated) {
		t.Fatalf("updated_at was not bumped: before=%v after=%v", initialUpdated, view.Chat.UpdatedAt)
	}
	chats, err := svc.ListChats(ctx, 0, 0)
	if err != nil || len(chats) != 2 || chats[0].ID != first.Chat.ID || chats[1].ID != second.Chat.ID {
		t.Fatalf("chat ordering: chats=%+v err=%v", chats, err)
	}

	// Fill to the per-chat limit and reject one more.
	batch := make([]ChatMessageInput, MaxChatMessages-len(view.Messages))
	for i := range batch {
		batch[i] = ChatMessageInput{Role: "user", Parts: messageParts(fmt.Sprintf("msg %d", i))}
	}
	if _, err := svc.AppendMessages(ctx, first.Chat.ID, batch); err != nil {
		t.Fatalf("fill to limit: %v", err)
	}
	if _, err := svc.AppendMessages(ctx, first.Chat.ID, []ChatMessageInput{{Role: "user", Parts: messageParts("overflow")}}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("over chat message limit: got %v, want ErrInvalidInput", err)
	}
}

// Covers BR-CHAT-06: deleting a chat is owner-only and removes its messages.
func TestDeleteChatRemovesMessagesAndIsOwnerOnly(t *testing.T) {
	store := newFakeChatStore()
	svc := NewChatService(store)
	owner := ctxWithPrincipal(principal(1, []string{"admin"}, nil))
	view, err := svc.CreateChat(owner, nil)
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	if _, err := svc.AppendMessages(owner, view.Chat.ID, []ChatMessageInput{{Role: "user", Parts: messageParts("hi")}}); err != nil {
		t.Fatalf("AppendMessages: %v", err)
	}
	if err := svc.DeleteChat(owner, view.Chat.ID); err != nil {
		t.Fatalf("DeleteChat: %v", err)
	}
	if _, err := svc.GetChat(owner, view.Chat.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetChat after delete: got %v, want ErrNotFound", err)
	}
	if len(store.messages[view.Chat.ID]) != 0 {
		t.Fatalf("messages were not removed with chat")
	}
	if err := svc.DeleteChat(owner, view.Chat.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second DeleteChat: got %v, want ErrNotFound", err)
	}
}
