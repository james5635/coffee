package resolver

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/graphql/model"
	"github.com/james5635/coffee/backend/service"
)

func graphChatMessages(rows []db.ChatMessage) ([]*model.ChatMessage, error) {
	result := make([]*model.ChatMessage, 0, len(rows))
	for _, row := range rows {
		var parts []any
		if err := json.Unmarshal(row.Parts, &parts); err != nil {
			return nil, fmt.Errorf("decode chat message parts: %w", err)
		}
		result = append(result, &model.ChatMessage{
			ID:        graphID(row.ID),
			Role:      row.Role,
			Parts:     model.JSON(parts),
			CreatedAt: row.CreatedAt,
		})
	}
	return result, nil
}

func graphChat(view service.ChatView) (*model.Chat, error) {
	messages, err := graphChatMessages(view.Messages)
	if err != nil {
		return nil, err
	}
	return &model.Chat{
		ID:        graphID(view.Chat.ID),
		Title:     view.Chat.Title,
		Messages:  messages,
		CreatedAt: view.Chat.CreatedAt,
		UpdatedAt: view.Chat.UpdatedAt,
	}, nil
}

// CreateChat is the resolver for the createChat field.
func (r *mutationResolver) CreateChat(ctx context.Context, title *string) (*model.Chat, error) {
	view, err := r.ChatService.CreateChat(ctx, title)
	if err != nil {
		return nil, err
	}
	return graphChat(view)
}

// AppendChatMessages is the resolver for the appendChatMessages field.
func (r *mutationResolver) AppendChatMessages(ctx context.Context, chatID string, messages []*model.ChatMessageInput) (*model.Chat, error) {
	id, err := parseGraphID(chatID)
	if err != nil {
		return nil, err
	}
	inputs := make([]service.ChatMessageInput, 0, len(messages))
	for _, message := range messages {
		if message == nil {
			return nil, fmt.Errorf("%w: chat message is required", service.ErrInvalidInput)
		}
		inputs = append(inputs, service.ChatMessageInput{
			Role:  message.Role,
			Parts: []any(message.Parts),
		})
	}
	view, err := r.ChatService.AppendMessages(ctx, id, inputs)
	if err != nil {
		return nil, err
	}
	return graphChat(view)
}

// RenameChat is the resolver for the renameChat field.
func (r *mutationResolver) RenameChat(ctx context.Context, id string, title string) (*model.Chat, error) {
	chatID, err := parseGraphID(id)
	if err != nil {
		return nil, err
	}
	chat, err := r.ChatService.RenameChat(ctx, chatID, title)
	if err != nil {
		return nil, err
	}
	return graphChat(service.ChatView{Chat: chat})
}

// DeleteChat is the resolver for the deleteChat field.
func (r *mutationResolver) DeleteChat(ctx context.Context, id string) (bool, error) {
	chatID, err := parseGraphID(id)
	if err != nil {
		return false, err
	}
	if err := r.ChatService.DeleteChat(ctx, chatID); err != nil {
		return false, err
	}
	return true, nil
}

// Chats is the resolver for the chats field.
func (r *queryResolver) Chats(ctx context.Context, pageSize *int32, pageOffset *int32) ([]*model.Chat, error) {
	rows, err := r.ChatService.ListChats(ctx, derefInt32(pageSize), derefInt32(pageOffset))
	if err != nil {
		return nil, err
	}
	result := make([]*model.Chat, 0, len(rows))
	for _, row := range rows {
		view, err := graphChat(service.ChatView{Chat: row})
		if err != nil {
			return nil, err
		}
		result = append(result, view)
	}
	return result, nil
}

// Chat is the resolver for the chat field.
func (r *queryResolver) Chat(ctx context.Context, id string) (*model.Chat, error) {
	chatID, err := parseGraphID(id)
	if err != nil {
		return nil, err
	}
	view, err := r.ChatService.GetChat(ctx, chatID)
	if err != nil {
		return nil, err
	}
	return graphChat(view)
}
