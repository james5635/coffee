package repository

import (
	"context"
	"errors"
	"fmt"

	db "github.com/james5635/coffee/backend/db"
)

// ChatRepository exposes the generated chat persistence queries.
type ChatRepository interface {
	CreateChat(ctx context.Context, params db.CreateChatParams) (db.Chat, error)
	GetChatByID(ctx context.Context, id int64) (db.Chat, error)
	ListChatsByUser(ctx context.Context, params db.ListChatsByUserParams) ([]db.Chat, error)
	UpdateChatTitle(ctx context.Context, params db.UpdateChatTitleParams) (db.Chat, error)
	TouchChat(ctx context.Context, id int64) (db.Chat, error)
	DeleteChat(ctx context.Context, id int64) (int64, error)
	InsertChatMessage(ctx context.Context, params db.InsertChatMessageParams) (db.ChatMessage, error)
	ListChatMessages(ctx context.Context, chatID int64) ([]db.ChatMessage, error)
	CountChatMessages(ctx context.Context, chatID int64) (int64, error)
}

func (p *Postgres) CreateChat(ctx context.Context, params db.CreateChatParams) (db.Chat, error) {
	return p.queries.CreateChat(ctx, params)
}

func (p *Postgres) GetChatByID(ctx context.Context, id int64) (db.Chat, error) {
	chat, err := p.queries.GetChatByID(ctx, id)
	if err != nil {
		return db.Chat{}, mapQueryError(err)
	}
	return chat, nil
}

func (p *Postgres) ListChatsByUser(ctx context.Context, params db.ListChatsByUserParams) ([]db.Chat, error) {
	return p.queries.ListChatsByUser(ctx, params)
}

func (p *Postgres) UpdateChatTitle(ctx context.Context, params db.UpdateChatTitleParams) (db.Chat, error) {
	chat, err := p.queries.UpdateChatTitle(ctx, params)
	if err != nil {
		return db.Chat{}, mapQueryError(err)
	}
	return chat, nil
}

func (p *Postgres) TouchChat(ctx context.Context, id int64) (db.Chat, error) {
	chat, err := p.queries.TouchChat(ctx, id)
	if err != nil {
		return db.Chat{}, mapQueryError(err)
	}
	return chat, nil
}

func (p *Postgres) DeleteChat(ctx context.Context, id int64) (int64, error) {
	return p.queries.DeleteChat(ctx, id)
}

func (p *Postgres) InsertChatMessage(ctx context.Context, params db.InsertChatMessageParams) (db.ChatMessage, error) {
	return p.queries.InsertChatMessage(ctx, params)
}

func (p *Postgres) ListChatMessages(ctx context.Context, chatID int64) ([]db.ChatMessage, error) {
	return p.queries.ListChatMessages(ctx, chatID)
}

func (p *Postgres) CountChatMessages(ctx context.Context, chatID int64) (int64, error) {
	return p.queries.CountChatMessages(ctx, chatID)
}

// ChatTx exposes the queries needed for an atomic message append.
type ChatTx interface {
	GetChatByID(ctx context.Context, id int64) (db.Chat, error)
	CountChatMessages(ctx context.Context, chatID int64) (int64, error)
	InsertChatMessage(ctx context.Context, params db.InsertChatMessageParams) (db.ChatMessage, error)
	TouchChat(ctx context.Context, id int64) (db.Chat, error)
}

// ChatStore is the persistence boundary consumed by ChatService.
type ChatStore interface {
	ChatRepository
	WithinChatTx(ctx context.Context, fn func(ChatTx) error) error
}

// WithinChatTx appends messages and touches the parent chat atomically.
func (p *Postgres) WithinChatTx(ctx context.Context, fn func(ChatTx) error) error {
	if fn == nil {
		return errors.New("chat transaction callback is required")
	}
	tx, err := p.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin chat transaction: %w", err)
	}
	defer tx.Rollback()
	if err := fn(&postgresChatTx{queries: p.queries.WithTx(tx)}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit chat transaction: %w", err)
	}
	return nil
}

type postgresChatTx struct{ queries *db.Queries }

func (tx *postgresChatTx) GetChatByID(ctx context.Context, id int64) (db.Chat, error) {
	chat, err := tx.queries.GetChatByID(ctx, id)
	if err != nil {
		return db.Chat{}, mapQueryError(err)
	}
	return chat, nil
}

func (tx *postgresChatTx) CountChatMessages(ctx context.Context, chatID int64) (int64, error) {
	return tx.queries.CountChatMessages(ctx, chatID)
}

func (tx *postgresChatTx) InsertChatMessage(ctx context.Context, params db.InsertChatMessageParams) (db.ChatMessage, error) {
	return tx.queries.InsertChatMessage(ctx, params)
}

func (tx *postgresChatTx) TouchChat(ctx context.Context, id int64) (db.Chat, error) {
	chat, err := tx.queries.TouchChat(ctx, id)
	if err != nil {
		return db.Chat{}, mapQueryError(err)
	}
	return chat, nil
}
