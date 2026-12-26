import { ChangeDetectionStrategy, Component } from '@angular/core';
import { AiPlanComponent } from './ai-plan.component';

@Component({
  selector: 'app-ai-plan-demo',
  standalone: true,
  imports: [AiPlanComponent],
  template: `
    <div class="flex max-w-sm flex-col gap-3 p-4">
      <app-ai-plan
        [streaming]="true"
        [plan]="{
          title: 'Plan: migrate to Base UI',
          steps: [
            { title: 'Install', status: 'done' },
            { title: 'Replace Radix imports', status: 'running' },
            { title: 'Typecheck', status: 'pending' }
          ]
        }"
      />
      <app-ai-plan
        [streaming]="false"
        [plan]="{
          title: 'Plan: completed',
          description: 'All steps are done.',
          steps: [{ title: 'Install', status: 'done' }, { title: 'Verify', status: 'done' }]
        }"
      />
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiPlanDemoComponent {}
