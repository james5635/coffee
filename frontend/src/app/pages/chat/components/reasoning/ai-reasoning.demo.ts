import { ChangeDetectionStrategy, Component } from '@angular/core';
import { AiReasoningComponent } from './ai-reasoning.component';

@Component({
  selector: 'app-ai-reasoning-demo',
  standalone: true,
  imports: [AiReasoningComponent],
  template: `
    <div class="flex max-w-sm flex-col gap-3 p-4">
      <app-ai-reasoning text="" [running]="true" />
      <app-ai-reasoning
        text="The deploy log has three phases. Image optimization reruns on every deploy because its cache key includes the commit hash."
        [running]="true"
      />
      <app-ai-reasoning
        text="The deploy log has three phases. Image optimization reruns on every deploy because its cache key includes the commit hash."
        [running]="false"
        duration="12s"
      />
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiReasoningDemoComponent {}
