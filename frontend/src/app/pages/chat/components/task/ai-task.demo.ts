import { ChangeDetectionStrategy, Component } from '@angular/core';
import { AiTaskComponent } from './ai-task.component';

@Component({
  selector: 'app-ai-task-demo',
  standalone: true,
  imports: [AiTaskComponent],
  template: `
    <div class="flex max-w-sm flex-col gap-3 p-4">
      <app-ai-task
        [streaming]="true"
        [task]="{
          title: 'Finding the project files',
          steps: [
            { title: 'Searched for generateMetadata', status: 'done' },
            { title: 'Reading app/layout.tsx', status: 'running' }
          ]
        }"
      />
      <app-ai-task
        [streaming]="false"
        [task]="{
          title: 'Found the project files',
          steps: [{ title: 'Read app/layout.tsx', status: 'done' }]
        }"
      />
      <app-ai-task
        [streaming]="false"
        [task]="{
          title: 'Failed to update the page metadata',
          steps: [{ title: 'Edit app/page.tsx', status: 'error' }]
        }"
      />
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiTaskDemoComponent {}
