-- +goose Up
-- BR-CHAT-01 / BR-CHAT-02: chats are private to their owning user.
CREATE TABLE chats (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  title TEXT NOT NULL DEFAULT 'New chat',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT chats_title_length CHECK (char_length(title) BETWEEN 1 AND 120)
);
CREATE INDEX chats_user_updated_idx ON chats (user_id, updated_at DESC, id DESC);

-- BR-CHAT-04 / BR-CHAT-06: message parts stay structured JSONB and disappear
-- with their chat.
CREATE TABLE chat_messages (
  id BIGSERIAL PRIMARY KEY,
  chat_id BIGINT NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
  role TEXT NOT NULL CHECK (role IN ('user', 'assistant', 'system', 'tool')),
  parts JSONB NOT NULL CHECK (jsonb_typeof(parts) = 'array'),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX chat_messages_chat_id_id_idx ON chat_messages (chat_id, id);

-- +goose Down
DROP TABLE IF EXISTS chat_messages;
DROP TABLE IF EXISTS chats;
