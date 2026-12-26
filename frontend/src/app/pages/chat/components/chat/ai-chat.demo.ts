import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { AiChatComponent, type AiChatStatus } from './ai-chat.component';
import type { AiMessage } from '../shared/ai-types';

@Component({
  selector: 'app-ai-chat-demo',
  standalone: true,
  imports: [AiChatComponent],
  template: `
    <div class="h-[34rem] w-full max-w-3xl rounded-xl border border-surface-200 dark:border-surface-700">
      <app-ai-chat
        [messages]="messages()"
        [status]="status()"
        [suggestions]="suggestions"
        [usage]="usage"
        (send)="onSend($event.text)"
        (stop)="status.set('idle')"
        (reset)="reset()"
      />
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiChatDemoComponent {
  readonly status = signal<AiChatStatus>('idle');
  readonly messages = signal<AiMessage[]>([
    { id: 'u1', role: 'user', parts: [{ type: 'text', text: 'Why is the checkout deploy so slow?' }] },
    {
      id: 'a1',
      role: 'assistant',
      parts: [
        { type: 'reasoning', text: 'Install and compile are under a minute. Image optimization takes almost four.', duration: '5s' },
        {
          type: 'tool',
          tool: {
            id: 't1', name: 'readBuildLog', label: 'Read the build log', state: 'output-available',
            input: { deployment: 'dpl_8Kx2' },
            output: { log: 'install    41s\ncompile    38s\nimages   3m 52s' },
          },
        },
        { type: 'text', text: 'Image optimization takes almost four minutes because its cache key includes the commit hash.\n\n```bash\npnpm build\n```' },
        { type: 'source', url: 'https://nextjs.org/docs', title: 'Image component' },
      ],
    },
  ]);
  readonly suggestions = ['Add a dark mode toggle', 'Fix the failing build', 'Write tests for the form'];
  readonly usage = { input: 8420, output: 1260, reasoning: 980, limit: 128000 };

  onSend(text: string): void {
    this.messages.update((current) => [
      ...current,
      { id: `u-${Date.now()}`, role: 'user', parts: [{ type: 'text', text }] },
      {
        id: `a-${Date.now()}`,
        role: 'assistant',
        parts: [
          { type: 'reasoning', text: 'Checking the project setup before answering.', running: true },
        ],
      },
    ]);
    this.status.set('streaming');
  }

  reset(): void {
    this.messages.set([]);
    this.status.set('idle');
  }
}
