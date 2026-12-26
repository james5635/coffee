import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import type { AiEffort, AiEffortLevel, AiOption } from '../shared/ai-types';
import { AiModelSelectorComponent } from './ai-model-selector.component';

@Component({
  selector: 'app-ai-model-selector-demo',
  standalone: true,
  imports: [AiModelSelectorComponent],
  template: `
    <div class="flex flex-col gap-4 p-4">
      <app-ai-model-selector
        [providers]="providers"
        [efforts]="efforts"
        [(model)]="model"
        [(effort)]="effort"
      />
      <app-ai-model-selector [providers]="providers" [efforts]="efforts" [showEffort]="false" />
      <p class="text-sm text-surface-600 dark:text-surface-400">Model: {{ model() }} · Effort: {{ effort() }}</p>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiModelSelectorDemoComponent {
  readonly providers: AiOption[] = [
    { id: 'gpt-5', name: 'GPT-5', group: 'OpenAI' },
    { id: 'gpt-5-mini', name: 'GPT-5 mini', group: 'OpenAI' },
    { id: 'claude-sonnet', name: 'Claude Sonnet', group: 'Anthropic' },
  ];
  readonly efforts: AiEffort[] = [
    { id: 'low', name: 'Low' },
    { id: 'medium', name: 'Medium' },
    { id: 'high', name: 'High' },
  ];
  readonly model = signal('gpt-5');
  readonly effort = signal<AiEffortLevel>('medium');
}
