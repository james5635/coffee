import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { AiChatComponent, type AiChatStatus } from './components/chat/ai-chat.component';
import type { AiPromptSubmit } from './components/prompt-input/ai-prompt-input.component';
import type { AiMessage } from './components/shared/ai-types';

/** Admin chat screen: presentational shell around the AI chat pattern. */
@Component({
  selector: 'app-chat',
  standalone: true,
  imports: [AiChatComponent],
  template: `
    <div class="h-full p-4 sm:px-6 md:px-10 md:py-6">
      <div class="mx-auto h-full max-w-3xl rounded-xl border border-surface-200 bg-surface-0 dark:border-surface-800 dark:bg-surface-900">
        <app-ai-chat
          [messages]="messages()"
          [status]="status()"
          (send)="onSend($event)"
          (stop)="onStop()"
          (reset)="onReset()"
        />
      </div>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ChatComponent {
  readonly messages = signal<AiMessage[]>([]);
  readonly status = signal<AiChatStatus>('idle');

  onSend(payload: AiPromptSubmit): void {
    this.messages.update((current) => [
      ...current,
      {
        id: `u-${Date.now()}`,
        role: 'user',
        parts: [{ type: 'text', text: payload.text }],
      },
    ]);
  }

  onStop(): void {
    this.status.set('idle');
  }

  onReset(): void {
    this.messages.set([]);
    this.status.set('idle');
  }
}
