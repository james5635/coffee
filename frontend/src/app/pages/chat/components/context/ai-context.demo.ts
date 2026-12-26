import { ChangeDetectionStrategy, Component } from '@angular/core';
import { AiContextComponent } from './ai-context.component';

@Component({
  selector: 'app-ai-context-demo',
  standalone: true,
  imports: [AiContextComponent],
  template: `
    <div class="flex gap-6 p-6">
      <app-ai-context [usage]="{ input: 8420, output: 1260, reasoning: 980, limit: 128000 }" />
      <app-ai-context [usage]="{ input: 96000, output: 4000, limit: 128000 }" />
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiContextDemoComponent {}
