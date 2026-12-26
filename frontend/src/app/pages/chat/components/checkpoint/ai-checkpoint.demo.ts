import { ChangeDetectionStrategy, Component } from '@angular/core';
import { AiCheckpointComponent } from './ai-checkpoint.component';

@Component({
  selector: 'app-ai-checkpoint-demo',
  standalone: true,
  imports: [AiCheckpointComponent],
  template: `
    <div class="p-4">
      <app-ai-checkpoint label="Button renamed" [canRestore]="true" />
      <app-ai-checkpoint label="Current state" [canRestore]="false" />
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiCheckpointDemoComponent {}
