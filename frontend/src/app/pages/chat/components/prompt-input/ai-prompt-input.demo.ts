import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import type { AiAttachment, AiEffort, AiOption } from '../shared/ai-types';
import { AiPromptInputComponent, type AiPromptSubmit } from './ai-prompt-input.component';

@Component({
  selector: 'app-ai-prompt-input-demo',
  standalone: true,
  imports: [AiPromptInputComponent],
  template: `
    <div class="flex max-w-lg flex-col gap-3 p-4">
      <app-ai-prompt-input
        [models]="models"
        [efforts]="efforts"
        [(attachments)]="attachments"
        (send)="onSend($event)"
        (attach)="onAttach($event)"
      />
      <app-ai-prompt-input [streaming]="true" />
      <app-ai-prompt-input [disabled]="true" />
      <p class="text-sm text-surface-600 dark:text-surface-400">Sent: {{ last() || 'none' }}</p>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiPromptInputDemoComponent {
  readonly models: AiOption[] = [
    { id: 'gpt-5', name: 'GPT-5', group: 'OpenAI' },
    { id: 'claude', name: 'Claude', group: 'Anthropic' },
  ];
  readonly efforts: AiEffort[] = [
    { id: 'low', name: 'Low' },
    { id: 'medium', name: 'Medium' },
    { id: 'high', name: 'High' },
  ];
  readonly attachments = signal<AiAttachment[]>([]);
  readonly last = signal('');

  onAttach(files: File[]): void {
    this.attachments.update((current) => [
      ...current,
      ...files.map((file, index) => ({ id: `${Date.now()}-${index}`, name: file.name })),
    ]);
  }

  onSend(payload: AiPromptSubmit): void {
    this.last.set(payload.text);
  }
}
