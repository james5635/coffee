package resolver

import (
	"encoding/json"
	"fmt"

	"github.com/james5635/coffee/backend/db"
	"github.com/james5635/coffee/backend/graphql/model"
	"github.com/james5635/coffee/backend/service"
)

// graphChatMessages renders stored chat message rows as GraphQL models,
// decoding the JSON parts payload of each message.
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

// graphChat renders a chat view (chat plus its ordered messages) as a GraphQL
// model.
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