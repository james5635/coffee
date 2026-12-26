import { ChangeDetectionStrategy, Component } from '@angular/core';
import type { AiToolPart } from '../shared/ai-types';
import { AiToolComponent } from './ai-tool.component';

@Component({
  selector: 'app-ai-tool-demo',
  standalone: true,
  imports: [AiToolComponent],
  template: `
    <div class="flex max-w-sm flex-col gap-2 p-4">
      <app-ai-tool [part]="running" [streaming]="true" />
      <app-ai-tool [part]="success" [streaming]="false" [defaultOpen]="true" />
      <app-ai-tool [part]="failed" [streaming]="false" [defaultOpen]="true" />
      <app-ai-tool [part]="denied" [streaming]="false" />
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiToolDemoComponent {
  readonly running: AiToolPart = {
    id: '1', name: 'runCommand', label: 'runCommand', state: 'input-available',
    input: { command: 'pnpm test' },
  };
  readonly success: AiToolPart = {
    ...this.running, id: '2', state: 'output-available', output: { stdout: 'Test Files 19 passed' },
  };
  readonly failed: AiToolPart = {
    ...this.running, id: '3', state: 'output-error', errorText: 'command not found: pnpm',
  };
  readonly denied: AiToolPart = { ...this.running, id: '4', state: 'output-denied' };
}
