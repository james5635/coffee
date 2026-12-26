import { ChangeDetectionStrategy, Component } from '@angular/core';
import type { AiSubagentRun } from '../shared/ai-types';
import { AiSubagentComponent } from './ai-subagent.component';

@Component({
  selector: 'app-ai-subagent-demo',
  standalone: true,
  imports: [AiSubagentComponent],
  template: `
    <div class="flex max-w-sm flex-col gap-3 p-4">
      <app-ai-subagent [run]="running" [streaming]="true" />
      <app-ai-subagent [run]="done" [streaming]="false" />
      <app-ai-subagent [run]="failed" [streaming]="false" />
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiSubagentDemoComponent {
  readonly running: AiSubagentRun = {
    id: '1', name: 'the research subagent', task: 'Find the cache bug',
    state: 'output-available', preliminary: true, duration: '12s',
    parts: [
      { type: 'tool', tool: {
        id: 't1', name: 'runCommand', label: 'runCommand', state: 'input-available',
        input: { command: 'grep -rn cacheKey scripts' },
      } },
    ],
  };
  readonly done: AiSubagentRun = {
    ...this.running, id: '2', state: 'output-available', preliminary: false,
    model: 'claude-sonnet-4.5', tools: ['runCommand'], duration: '48s',
    parts: [...this.running.parts, { type: 'text', text: 'The cache is keyed on the commit SHA.' }],
  };
  readonly failed: AiSubagentRun = { ...this.running, id: '3', state: 'output-error' };
}
