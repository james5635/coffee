import { ChangeDetectionStrategy, Component, OnDestroy, computed, inject } from '@angular/core';
import { Chat } from '@ai-sdk/angular';
import { DefaultChatTransport } from 'ai/ui';
import { AuthStateService } from '../../services/auth-state.service';
import { AiChatComponent } from './components/chat/ai-chat.component';
import type { AiPromptSubmit } from './components/prompt-input/ai-prompt-input.component';
import { toAiChatStatus, toAiMessages } from './chat-adapter';

const SUGGESTIONS = [
  'How do I close out a shift at the register?',
  'What should a barista check before opening?',
  'How are refunds recorded?',
];

/** Admin chat screen backed by the AI SDK Angular Chat controller. */
@Component({
  selector: 'app-chat',
  standalone: true,
  imports: [AiChatComponent],
  template: `
    <div class="h-full overflow-hidden p-4 sm:px-6 md:px-10 md:py-6">
      <div class="mx-auto flex h-full min-h-0 max-w-3xl flex-col gap-3">
        @if (chat.error; as error) {
          <div
            role="alert"
            class="rounded-lg border border-red-200 bg-red-50 px-4 py-2 text-sm text-red-800 dark:border-red-900 dark:bg-red-950 dark:text-red-200"
          >
            {{ error.message }}
          </div>
        }
        <div class="min-h-0 flex-1 overflow-hidden rounded-xl border border-surface-200 bg-surface-0 dark:border-surface-800 dark:bg-surface-900">
          <app-ai-chat
            [messages]="aiMessages()"
            [status]="aiStatus()"
            [suggestions]="suggestions"
            title="Counter Assistant"
            subtitle="Ask about shop operations, menu and staff workflow."
            emptyDescription="Ask a question about the counter, orders or prep queue."
            (send)="onSend($event)"
            (stop)="onStop()"
            (reset)="onReset()"
            (retry)="onRetry($event)"
            (edit)="onEdit($event)"
          />
        </div>
      </div>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ChatComponent implements OnDestroy {
  private readonly authState = inject(AuthStateService);

  readonly chat = new Chat({
    transport: new DefaultChatTransport({
      api: '/api/chat',
      headers: () => ({ Authorization: `Bearer ${this.authState.accessToken() ?? ''}` }),
    }),
  });

  readonly suggestions = SUGGESTIONS;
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

  onReset(): void {
    this.chat.messages = [];
    this.chat.clearError();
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

  ngOnDestroy(): void {
    void this.chat.dispose();
  }
}
