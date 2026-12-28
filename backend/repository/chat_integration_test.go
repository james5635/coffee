package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/testutil"
)

// Covers BR-CHAT-04, BR-CHAT-05 and BR-CHAT-06 against real PostgreSQL:
// JSONB parts, updated_at touch, listing order and cascade deletion.
func TestChatPersistenceAndCascadeDelete(t *testing.T) {
	ctx := context.Background()
	conn := testutil.Postgres(t)
	p := &Postgres{conn: conn, queries: db.New(conn)}

	user, err := p.CreateUser(ctx, db.CreateUserParams{
		Email:        fmt.Sprintf("chat.%d@example.com", time.Now().UnixNano()),
		PasswordHash: "$2a$10$integrationtestdummyhash",
		DisplayName:  "Chat Owner",
	})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	t.Cleanup(func() {
		_, _ = conn.ExecContext(ctx, "DELETE FROM users WHERE id = $1", user.ID)
	})

	first, err := p.CreateChat(ctx, db.CreateChatParams{UserID: user.ID, Title: "First"})
	if err != nil {
		t.Fatalf("CreateChat first: %v", err)
	}
	second, err := p.CreateChat(ctx, db.CreateChatParams{UserID: user.ID, Title: "Second"})
	if err != nil {
		t.Fatalf("CreateChat second: %v", err)
	}
	time.Sleep(2 * time.Millisecond)

	parts := json.RawMessage(`[{"type":"text","text":"Hello"}]`)
	if _, err := p.InsertChatMessage(ctx, db.InsertChatMessageParams{
		ChatID: first.ID,
		Role:   "user",
		Parts:  parts,
	}); err != nil {
		t.Fatalf("InsertChatMessage: %v", err)
	}
	touched, err := p.TouchChat(ctx, first.ID)
	if err != nil {
		t.Fatalf("TouchChat: %v", err)
	}
	if !touched.UpdatedAt.After(first.UpdatedAt) {
		t.Fatalf("updated_at not bumped: before=%v after=%v", first.UpdatedAt, touched.UpdatedAt)
	}

	chats, err := p.ListChatsByUser(ctx, db.ListChatsByUserParams{UserID: user.ID, Limit: 10})
	if err != nil || len(chats) != 2 || chats[0].ID != first.ID || chats[1].ID != second.ID {
		t.Fatalf("ListChatsByUser: chats=%+v err=%v", chats, err)
	}
	messages, err := p.ListChatMessages(ctx, first.ID)
	if err != nil || len(messages) != 1 || messages[0].Role != "user" {
		t.Fatalf("ListChatMessages: messages=%+v err=%v", messages, err)
	}
	var decoded []map[string]any
	if err := json.Unmarshal(messages[0].Parts, &decoded); err != nil || len(decoded) != 1 || decoded[0]["text"] != "Hello" {
		t.Fatalf("stored JSONB parts: %s err=%v", messages[0].Parts, err)
	}

	deleted, err := p.DeleteChat(ctx, first.ID)
	if err != nil || deleted != 1 {
		t.Fatalf("DeleteChat: deleted=%d err=%v", deleted, err)
	}
	count, err := p.CountChatMessages(ctx, first.ID)
	if err != nil || count != 0 {
		t.Fatalf("messages cascade: count=%d err=%v", count, err)
	}
	if _, err := p.GetChatByID(ctx, first.ID); err != ErrNotFound {
		t.Fatalf("GetChatByID after delete: got %v, want ErrNotFound", err)
	}
}
