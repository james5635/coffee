import {
  ChangeDetectionStrategy,
  Component,
  OnDestroy,
  computed,
  inject,
  signal,
} from '@angular/core';
import { ButtonModule } from '@openng/optimus-ui/button';
import { DialogModule } from '@openng/optimus-ui/dialog';
import { MessageService } from '@openng/optimus-ui/api';
import { Chat } from '@ai-sdk/angular';
import type { UIMessage } from 'ai';
import { DefaultChatTransport } from 'ai/ui';
import { AuthStateService } from '../../services/auth-state.service';
import { ChatHistoryService, type ChatSummary } from '../../services/chat-history.service';
import { AiChatComponent } from './components/chat/ai-chat.component';
import type { AiPromptSubmit } from './components/prompt-input/ai-prompt-input.component';
import { toAiChatStatus, toAiMessages } from './chat-adapter';

const DEFAULT_TITLE = 'New chat';

/** Derives a chat title from the first user text message. */
export function deriveChatTitle(messages: UIMessage[]): string {
  for (const message of messages) {
    if (message.role !== 'user') {
      continue;
    }
    for (const part of message.parts) {
      if (part.type === 'text' && part.text.trim()) {
        return part.text.trim().replace(/\s+/g, ' ').slice(0, 120);
      }
    }
  }
  return DEFAULT_TITLE;
}

/** Admin chat screen backed by the AI SDK Angular Chat controller. */
@Component({
  selector: 'app-chat',
  standalone: true,
  imports: [AiChatComponent, ButtonModule, DialogModule],
  template: `
    <div class="flex h-full min-h-0 flex-col overflow-hidden">
      <header
        class="flex shrink-0 items-center justify-between gap-3 border-b border-surface-200 px-6 py-3 dark:border-surface-800"
      >
        <h1 class="min-w-0 truncate text-base font-semibold tracking-tight">{{ chatTitle() }}</h1>
        <div class="flex shrink-0 items-center gap-1">
          <p-button
            icon="pi pi-plus"
            label="New chat"
            severity="secondary"
            [text]="true"
            size="small"
            ariaLabel="New chat"
            (onClick)="startNewChat()"
          />
          <p-button
            icon="pi pi-search"
            severity="secondary"
            [text]="true"
            [rounded]="true"
            ariaLabel="Search chat history"
            (onClick)="openHistory()"
          />
        </div>
      </header>

      <div class="min-h-0 flex-1 overflow-hidden">
        <app-ai-chat
          [messages]="aiMessages()"
          [status]="aiStatus()"
          title=""
          emptyDescription="Ask a question about the counter, orders or preparation."
          (send)="onSend($event)"
          (stop)="onStop()"
          (retry)="onRetry($event)"
          (edit)="onEdit($event)"
        />
      </div>
    </div>

    <p-dialog
      header="Chat history"
      [(visible)]="historyOpen"
      [modal]="true"
      [draggable]="false"
      [resizable]="false"
      [style]="{ width: '32rem', maxWidth: '95vw' }"
    >
      <div class="flex flex-col gap-3">
        <input
          type="search"
          [value]="historyFilter()"
          (input)="historyFilter.set($any($event.target).value)"
          placeholder="Search chats"
          aria-label="Search chats"
          class="w-full rounded-xl border border-surface-200 bg-white px-3 py-2 text-sm outline-none focus:border-primary dark:border-surface-800 dark:bg-surface-900"
        />
        @if (historyLoading()) {
          <p class="py-6 text-center text-sm text-surface-500">Loading chat history...</p>
        } @else if (filteredHistory().length === 0) {
          <p class="py-6 text-center text-sm text-surface-500">No saved chats yet.</p>
        } @else {
          <ul class="flex max-h-80 flex-col gap-1 overflow-y-auto">
            @for (entry of filteredHistory(); track entry.id) {
              <li>
                <button
                  type="button"
                  class="flex w-full flex-col gap-0.5 rounded-xl px-3 py-2 text-left transition-colors hover:bg-surface-100 dark:hover:bg-surface-800"
                  (click)="openChat(entry.id)"
                >
                  <span class="truncate text-sm font-medium">{{ entry.title }}</span>
                  <span class="text-xs text-surface-500">{{ formatDate(entry.updatedAt) }}</span>
                </button>
              </li>
            }
          </ul>
        }
      </div>
    </p-dialog>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ChatComponent implements OnDestroy {
  private readonly authState = inject(AuthStateService);
  private readonly messageService = inject(MessageService);
  private readonly historyService = inject(ChatHistoryService);

  readonly chatTitle = signal(DEFAULT_TITLE);
  readonly historyOpen = signal(false);
  readonly historyFilter = signal('');
  readonly historyLoading = signal(false);
  readonly history = signal<ChatSummary[]>([]);
  readonly filteredHistory = computed(() => {
    const query = this.historyFilter().trim().toLowerCase();
    if (!query) {
      return this.history();
    }
    return this.history().filter((entry) => entry.title.toLowerCase().includes(query));
  });

  private readonly activeChatId = signal<string | null>(null);
  private readonly savedMessageCount = signal(0);
  private saveQueue: Promise<void> = Promise.resolve();

  readonly chat = new Chat({
    transport: new DefaultChatTransport({
      api: '/api/chat',
      headers: () => ({ Authorization: `Bearer ${this.authState.accessToken() ?? ''}` }),
    }),
    onError: (error) => {
      this.messageService.add({ detail: error.message, severity: 'error' });
    },
    onFinish: ({ messages, isAbort, isError }) => {
      if (!isAbort && !isError) {
        this.scheduleSave(messages);
      }
    },
  });

  readonly aiMessages = computed(() => toAiMessages(this.chat.messages));
  readonly aiStatus = computed(() => toAiChatStatus(this.chat.status));

  onSend(payload: AiPromptSubmit): void {
    if (!payload.text.trim()) {
      return;
    }
    void this.chat.sendMessage({ text: payload.text });
  }

  onStop(): void {
    void this.chat.stop();
  }

  onRetry(messageId: string): void {
    void this.chat.regenerate({ messageId });
  }

  onEdit(payload: { id: string; text: string }): void {
    if (!payload.text.trim()) {
      return;
    }
    void this.chat.sendMessage({ text: payload.text, messageId: payload.id });
  }

  async openHistory(): Promise<void> {
    this.historyOpen.set(true);
    this.historyFilter.set('');
    this.historyLoading.set(true);
    try {
      this.history.set(await this.historyService.list());
    } catch (error) {
      this.showError(error, 'Unable to load chat history');
    } finally {
      this.historyLoading.set(false);
    }
  }

  startNewChat(): void {
    this.chat.messages = [];
    this.chat.clearError();
    this.activeChatId.set(null);
    this.chatTitle.set(DEFAULT_TITLE);
    this.savedMessageCount.set(0);
    this.historyOpen.set(false);
  }

  async openChat(id: string): Promise<void> {
    try {
      const detail = await this.historyService.get(id);
      if (!detail) {
        this.messageService.add({ detail: 'Chat not found', severity: 'error' });
        return;
      }
      const restored: UIMessage[] = detail.messages
        .filter(
          (message) =>
            message.role === 'user' || message.role === 'assistant' || message.role === 'system',
        )
        .map((message) => ({
          id: message.id,
          role: message.role as UIMessage['role'],
          parts: Array.isArray(message.parts) ? (message.parts as UIMessage['parts']) : [],
        }));
      this.chat.messages = restored;
      this.activeChatId.set(detail.id);
      this.chatTitle.set(detail.title);
      this.savedMessageCount.set(restored.length);
      this.historyOpen.set(false);
    } catch (error) {
      this.showError(error, 'Unable to open chat');
    }
  }

  formatDate(value: string): string {
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) {
      return '';
    }
    return date.toLocaleString(undefined, {
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  }

  ngOnDestroy(): void {
    void this.chat.dispose();
  }

  /** Serializes auto-saves so overlapping responses never duplicate messages. */
  private scheduleSave(messages: UIMessage[]): void {
    this.saveQueue = this.saveQueue
      .then(() => this.persistMessages(messages))
      .catch((error) => this.showError(error, 'Unable to save chat'));
  }

  private async persistMessages(messages: UIMessage[]): Promise<void> {
    const unsaved = messages.slice(this.savedMessageCount());
    if (unsaved.length === 0) {
      return;
    }
    let id = this.activeChatId();
    if (!id) {
      const created = await this.historyService.create(deriveChatTitle(messages));
      id = created.id;
      this.activeChatId.set(id);
      this.chatTitle.set(created.title);
    }
    const summary = await this.historyService.append(id, unsaved);
    this.savedMessageCount.update((count) => count + unsaved.length);
    this.chatTitle.set(summary.title);
  }

  private showError(error: unknown, fallback: string): void {
    this.messageService.add({
      detail: error instanceof Error ? `${fallback}: ${error.message}` : fallback,
      severity: 'error',
    });
  }
}
