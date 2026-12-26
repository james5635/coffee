import { ChangeDetectionStrategy, Component } from '@angular/core';
import { AiQueueComponent } from './ai-queue.component';

@Component({
  selector: 'app-ai-queue-demo',
  standalone: true,
  imports: [AiQueueComponent],
  template: `
    <div class="max-w-sm p-4">
      <app-ai-queue
        [streaming]="true"
        [todos]="[
          { content: 'Add a dark variant to the theme tokens', status: 'completed' },
          { content: 'Read the theme from a cookie', status: 'in_progress', description: 'Server renders the right theme.' },
          { content: 'Add a toggle to the settings page', status: 'pending' }
        ]"
      />
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiQueueDemoComponent {}
