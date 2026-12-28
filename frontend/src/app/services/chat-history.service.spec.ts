import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  AppendChatMessagesDocument,
  ChatDocument,
  ChatsDocument,
  CreateChatDocument,
  DeleteChatDocument,
  RenameChatDocument,
} from '../../graphql/generated/graphql';
import { AuthService } from './auth.service';
import { ChatHistoryService } from './chat-history.service';

const summary = {
  id: 'chat-1',
  title: 'Morning shift',
  createdAt: '2026-12-28T09:00:00Z',
  updatedAt: '2026-12-28T09:05:00Z',
};

function serviceWith(query: ReturnType<typeof vi.fn>): ChatHistoryService {
  TestBed.resetTestingModule();
  TestBed.configureTestingModule({
    providers: [{ provide: AuthService, useValue: { query } }],
  });
  return TestBed.inject(ChatHistoryService);
}

describe('ChatHistoryService', () => {
  afterEach(() => TestBed.resetTestingModule());

  it('lists chats and returns null for a missing chat', async () => {
    const query = vi.fn().mockResolvedValueOnce({ data: { chats: [summary] } });
    const service = serviceWith(query);

    expect(await service.list()).toEqual([summary]);
    expect(query).toHaveBeenCalledWith({ query: ChatsDocument });

    query.mockResolvedValueOnce({ data: { chat: null } });
    expect(await service.get('missing')).toBeNull();
    expect(query).toHaveBeenLastCalledWith({ query: ChatDocument, variables: { id: 'missing' } });
  });

  it('creates a chat and appends UI messages with role and parts only', async () => {
    const query = vi
      .fn()
      .mockResolvedValueOnce({ data: { createChat: summary } })
      .mockResolvedValueOnce({ data: { appendChatMessages: summary } });
    const service = serviceWith(query);

    expect(await service.create('Shift notes')).toEqual(summary);
    expect(query).toHaveBeenNthCalledWith(1, {
      query: CreateChatDocument,
      variables: { title: 'Shift notes' },
    });

    const messages = [
      {
        id: 'u1',
        role: 'user' as const,
        parts: [{ type: 'text' as const, text: 'Hello' }],
      },
      {
        id: 'a1',
        role: 'assistant' as const,
        parts: [{ type: 'text' as const, text: 'Hi', state: 'done' as const }],
      },
    ];
    expect(await service.append('chat-1', messages)).toEqual(summary);
    expect(query).toHaveBeenNthCalledWith(2, {
      query: AppendChatMessagesDocument,
      variables: {
        chatId: 'chat-1',
        messages: [
          { role: 'user', parts: [{ type: 'text', text: 'Hello' }] },
          { role: 'assistant', parts: [{ type: 'text', text: 'Hi', state: 'done' }] },
        ],
      },
    });
  });

  it('renames and deletes chats', async () => {
    const query = vi
      .fn()
      .mockResolvedValueOnce({ data: { renameChat: { ...summary, title: 'Renamed' } } })
      .mockResolvedValueOnce({ data: { deleteChat: true } });
    const service = serviceWith(query);

    expect((await service.rename('chat-1', 'Renamed')).title).toBe('Renamed');
    expect(query).toHaveBeenNthCalledWith(1, {
      query: RenameChatDocument,
      variables: { id: 'chat-1', title: 'Renamed' },
    });
    expect(await service.delete('chat-1')).toBe(true);
    expect(query).toHaveBeenNthCalledWith(2, {
      query: DeleteChatDocument,
      variables: { id: 'chat-1' },
    });
  });

  it('surfaces GraphQL error codes', async () => {
    const query = vi.fn().mockResolvedValue({
      errors: [{ message: 'forbidden', extensions: { code: 'FORBIDDEN' } }],
    });
    const service = serviceWith(query);

    await expect(service.list()).rejects.toThrow('FORBIDDEN: forbidden');
    await expect(service.get('chat-1')).rejects.toThrow('FORBIDDEN: forbidden');
  });
});
