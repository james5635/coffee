import { ChangeDetectionStrategy, Component } from '@angular/core';
import type { AiMessage } from '../shared/ai-types';
import { AiMessageComponent } from './ai-message.component';

@Component({
  selector: 'app-ai-message-demo',
  standalone: true,
  imports: [AiMessageComponent],
  template: `
    <div class="flex max-w-2xl flex-col gap-6 p-4">
      @for (message of messages; track message.id) {
        <app-ai-message [message]="message" />
      }
      <app-ai-message [message]="streaming" [streaming]="true" />
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiMessageDemoComponent {
  readonly messages: AiMessage[] = [
    { id: 'u1', role: 'user', parts: [{ type: 'text', text: 'How do I add a settings dialog?' }] },
    {
      id: 'a1',
      role: 'assistant',
      parts: [
        {
          type: 'tool',
          tool: {
            id: 't1', name: 'runCommand', label: 'runCommand', state: 'output-available',
            input: { command: 'pnpm build' }, output: { stdout: '✓ Compiled successfully' },
          },
        },
        {
          type: 'text',
          text: 'Install Dialog and wrap the gear button in a **DialogTrigger**.\n\n```bash\npnpm add dialog\n```',
        },
      ],
    },
  ];
  readonly streaming: AiMessage = {
    id: 'a2',
    role: 'assistant',
    parts: [{ type: 'reasoning', text: 'Checking the theme tokens...', running: true }],
  };
}
