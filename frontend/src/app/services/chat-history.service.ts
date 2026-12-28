import { inject, Injectable } from '@angular/core';
import type { UIMessage } from 'ai';
import {
  AppendChatMessagesDocument,
  AppendChatMessagesMutation,
  ChatDocument,
  ChatQuery,
  ChatsDocument,
  ChatsQuery,
  CreateChatDocument,
  CreateChatMutation,
  DeleteChatDocument,
  DeleteChatMutation,
  RenameChatDocument,
  RenameChatMutation,
} from '../../graphql/generated/graphql';
import { AuthService } from './auth.service';
import { GraphQLError, GraphQLResponse, graphQLErrorCode } from './graphql.service';

export type ChatSummary = ChatsQuery['chats'][number];
export type ChatDetail = NonNullable<ChatQuery['chat']>;
export type ChatRecord = ChatDetail['messages'][number];

/** Authenticated, owner-scoped chat history backed by the backend GraphQL API. */
@Injectable({ providedIn: 'root' })
export class ChatHistoryService {
  private readonly auth = inject(AuthService);

  async list(): Promise<ChatSummary[]> {
    const response = await this.auth.query<ChatsQuery>({ query: ChatsDocument });
    return this.unwrap(response, response.data?.chats, 'load chat history');
  }

  async get(id: string): Promise<ChatDetail | null> {
    const response = await this.auth.query<ChatQuery>({
      query: ChatDocument,
      variables: { id },
    });
    const error = response.errors?.[0];
    if (error) {
      this.throwGraphQLError(error, 'load chat');
    }
    return response.data?.chat ?? null;
  }

  async create(title?: string): Promise<ChatSummary> {
    const response = await this.auth.query<CreateChatMutation>({
      query: CreateChatDocument,
      variables: { title: title ?? null },
    });
    return this.unwrap(response, response.data?.createChat, 'create chat');
  }

  /** Appends new AI SDK UI messages (role + parts) to an existing chat. */
  async append(chatId: string, messages: UIMessage[]): Promise<ChatSummary> {
    const response = await this.auth.query<AppendChatMessagesMutation>({
      query: AppendChatMessagesDocument,
      variables: {
        chatId,
        messages: messages.map((message) => ({ role: message.role, parts: message.parts })),
      },
    });
    return this.unwrap(response, response.data?.appendChatMessages, 'save chat messages');
  }

  async rename(id: string, title: string): Promise<ChatSummary> {
    const response = await this.auth.query<RenameChatMutation>({
      query: RenameChatDocument,
      variables: { id, title },
    });
    return this.unwrap(response, response.data?.renameChat, 'rename chat');
  }

  async delete(id: string): Promise<boolean> {
    const response = await this.auth.query<DeleteChatMutation>({
      query: DeleteChatDocument,
      variables: { id },
    });
    return this.unwrap(response, response.data?.deleteChat, 'delete chat');
  }

  private unwrap<T>(
    response: GraphQLResponse<unknown>,
    value: T | null | undefined,
    action: string,
  ): T {
    const error = response.errors?.[0];
    if (error) {
      this.throwGraphQLError(error, action);
    }
    if (value === undefined || value === null) {
      throw new Error(`Unable to ${action}.`);
    }
    return value;
  }

  private throwGraphQLError(error: GraphQLError, action: string): never {
    throw new Error(
      `${graphQLErrorCode(error) ?? 'INTERNAL'}: ${error.message ?? `Unable to ${action}`}`,
    );
  }
}
