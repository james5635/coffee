package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/repository"
	"github.com/james5635/coffee/backend/utils"
)

const (
	DefaultChatTitle      = "New chat"
	MaxChatTitleLength    = 120
	MaxChatMessages       = 50
	MaxChatPartsPerCreate = 50
	MaxChatAppendMessages = 50
	MaxChatAppendText     = 100_000
	DefaultChatPageSize   = 50
	MaxChatPageSize       = 100
)

// ChatMessageInput is the service-layer representation of one appended message.
type ChatMessageInput struct {
	Role  string
	Parts []any
}

// ChatView pairs a chat with its ordered messages.
type ChatView struct {
	Chat     db.Chat
	Messages []db.ChatMessage
}

type chatService struct {
	store repository.ChatStore
}

func NewChatService(store repository.ChatStore) ChatService {
	return &chatService{store: store}
}

func normalizeChatTitle(title string, allowDefault bool) (string, error) {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" && allowDefault {
		return DefaultChatTitle, nil
	}
	if trimmed == "" || utf8.RuneCountInString(trimmed) > MaxChatTitleLength {
		return "", fmt.Errorf("%w: invalid chat title", ErrInvalidInput)
	}
	return trimmed, nil
}

func validateChatPage(pageSize, pageOffset int32) (int32, int32, error) {
	if pageSize < 0 || pageOffset < 0 {
		return 0, 0, fmt.Errorf("%w: invalid chat pagination", ErrInvalidInput)
	}
	if pageSize == 0 {
		pageSize = DefaultChatPageSize
	}
	if pageSize > MaxChatPageSize {
		pageSize = MaxChatPageSize
	}
	return pageSize, pageOffset, nil
}

type encodedChatMessage struct {
	role  string
	parts json.RawMessage
}

func validateChatMessages(messages []ChatMessageInput) ([]encodedChatMessage, error) {
	if len(messages) == 0 || len(messages) > MaxChatAppendMessages {
		return nil, fmt.Errorf("%w: chat messages must be 1..%d", ErrInvalidInput, MaxChatAppendMessages)
	}
	encoded := make([]encodedChatMessage, 0, len(messages))
	totalText := 0
	for _, message := range messages {
		switch message.Role {
		case "user", "assistant", "system", "tool":
		default:
			return nil, fmt.Errorf("%w: invalid chat message role", ErrInvalidInput)
		}
		if len(message.Parts) == 0 || len(message.Parts) > MaxChatPartsPerCreate {
			return nil, fmt.Errorf("%w: invalid chat message parts", ErrInvalidInput)
		}
		for _, part := range message.Parts {
			object, ok := part.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("%w: chat message part must be an object", ErrInvalidInput)
			}
			if text, ok := object["text"].(string); ok {
				totalText += utf8.RuneCountInString(text)
			}
		}
		if totalText > MaxChatAppendText {
			return nil, fmt.Errorf("%w: chat message text too large", ErrInvalidInput)
		}
		parts, err := json.Marshal(message.Parts)
		if err != nil {
			return nil, fmt.Errorf("%w: chat message parts are not JSON", ErrInvalidInput)
		}
		encoded = append(encoded, encodedChatMessage{role: message.Role, parts: parts})
	}
	return encoded, nil
}

func chatRepoError(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	}
	return err
}

func (s *chatService) ownedChat(ctx context.Context, chatID int64) (db.Chat, utils.Principal, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return db.Chat{}, utils.Principal{}, err
	}
	if chatID < 1 {
		return db.Chat{}, utils.Principal{}, fmt.Errorf("%w: chat is required", ErrInvalidInput)
	}
	chat, err := s.store.GetChatByID(ctx, chatID)
	if err != nil {
		return db.Chat{}, utils.Principal{}, chatRepoError(err)
	}
	if chat.UserID != principal.UserID {
		return db.Chat{}, utils.Principal{}, fmt.Errorf("%w: chat belongs to another user", ErrForbidden)
	}
	return chat, principal, nil
}

func (s *chatService) CreateChat(ctx context.Context, title *string) (ChatView, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return ChatView{}, err
	}
	requested := ""
	if title != nil {
		requested = *title
	}
	normalized, err := normalizeChatTitle(requested, true)
	if err != nil {
		return ChatView{}, err
	}
	chat, err := s.store.CreateChat(ctx, db.CreateChatParams{
		UserID: principal.UserID,
		Title:  normalized,
	})
	if err != nil {
		return ChatView{}, fmt.Errorf("create chat: %w", err)
	}
	return ChatView{Chat: chat}, nil
}

func (s *chatService) ListChats(ctx context.Context, pageSize, pageOffset int32) ([]db.Chat, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return nil, err
	}
	size, offset, err := validateChatPage(pageSize, pageOffset)
	if err != nil {
		return nil, err
	}
	return s.store.ListChatsByUser(ctx, db.ListChatsByUserParams{
		UserID: principal.UserID,
		Limit:  size,
		Offset: offset,
	})
}

func (s *chatService) GetChat(ctx context.Context, chatID int64) (ChatView, error) {
	chat, _, err := s.ownedChat(ctx, chatID)
	if err != nil {
		return ChatView{}, err
	}
	messages, err := s.store.ListChatMessages(ctx, chatID)
	if err != nil {
		return ChatView{}, fmt.Errorf("list chat messages: %w", err)
	}
	return ChatView{Chat: chat, Messages: messages}, nil
}

func (s *chatService) AppendMessages(ctx context.Context, chatID int64, messages []ChatMessageInput) (ChatView, error) {
	principal, err := principalFor(ctx)
	if err != nil {
		return ChatView{}, err
	}
	if chatID < 1 {
		return ChatView{}, fmt.Errorf("%w: chat is required", ErrInvalidInput)
	}
	encoded, err := validateChatMessages(messages)
	if err != nil {
		return ChatView{}, err
	}

	var updated db.Chat
	err = s.store.WithinChatTx(ctx, func(tx repository.ChatTx) error {
		chat, err := tx.GetChatByID(ctx, chatID)
		if err != nil {
			return chatRepoError(err)
		}
		if chat.UserID != principal.UserID {
			return fmt.Errorf("%w: chat belongs to another user", ErrForbidden)
		}
		count, err := tx.CountChatMessages(ctx, chatID)
		if err != nil {
			return err
		}
		if count+int64(len(encoded)) > MaxChatMessages {
			return fmt.Errorf("%w: chat message limit reached", ErrInvalidInput)
		}
		for _, message := range encoded {
			if _, err := tx.InsertChatMessage(ctx, db.InsertChatMessageParams{
				ChatID: chatID,
				Role:   message.role,
				Parts:  message.parts,
			}); err != nil {
				return err
			}
		}
		if _, err := tx.TouchChat(ctx, chatID); err != nil {
			return chatRepoError(err)
		}
		updated, err = tx.GetChatByID(ctx, chatID)
		return err
	})
	if err != nil {
		return ChatView{}, err
	}
	saved, err := s.store.ListChatMessages(ctx, chatID)
	if err != nil {
		return ChatView{}, fmt.Errorf("list chat messages: %w", err)
	}
	return ChatView{Chat: updated, Messages: saved}, nil
}

func (s *chatService) RenameChat(ctx context.Context, chatID int64, title string) (db.Chat, error) {
	chat, _, err := s.ownedChat(ctx, chatID)
	if err != nil {
		return db.Chat{}, err
	}
	normalized, err := normalizeChatTitle(title, false)
	if err != nil {
		return db.Chat{}, err
	}
	if normalized == chat.Title {
		return chat, nil
	}
	updated, err := s.store.UpdateChatTitle(ctx, db.UpdateChatTitleParams{
		ID:    chatID,
		Title: normalized,
	})
	if err != nil {
		return db.Chat{}, chatRepoError(err)
	}
	return updated, nil
}

func (s *chatService) DeleteChat(ctx context.Context, chatID int64) error {
	if _, _, err := s.ownedChat(ctx, chatID); err != nil {
		return err
	}
	deleted, err := s.store.DeleteChat(ctx, chatID)
	if err != nil {
		return err
	}
	if deleted == 0 {
		return ErrNotFound
	}
	return nil
}
