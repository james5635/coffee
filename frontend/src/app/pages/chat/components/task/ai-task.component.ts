import { ChangeDetectionStrategy, Component, computed, input, model } from '@angular/core';
import { AiTraceComponent } from '../shared/ai-trace.component';
import type { AiStatus, AiTask } from '../shared/ai-types';

/** A unit of work whose steps appear as the agent performs them. */
@Component({
  selector: 'app-ai-task',
  standalone: true,
  imports: [AiTraceComponent],
  template: `
    <app-ai-trace
      [title]="task().title"
      [status]="status()"
      [collapsible]="true"
      [running]="status() === 'running'"
      [(open)]="open"
    >
      <div class="flex flex-col gap-1">
        @for (step of task().steps; track step.title) {
          <app-ai-trace
            [collapsible]="false"
            [title]="step.title"
            [status]="stepStatus(step.status)"
          />
        }
      </div>
    </app-ai-trace>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiTaskComponent {
  readonly task = input.required<AiTask>();
  readonly streaming = input(false);
  readonly open = model<boolean | undefined>(undefined);

  readonly status = computed<AiStatus>(() => {
    if (this.task().steps.some((step) => step.status === 'error')) {
      return 'error';
    }
    if (this.streaming() && this.task().steps.some((step) => step.status === 'running')) {
      return 'running';
    }
    return 'success';
  });

  stepStatus(status: AiTask['steps'][number]['status']): AiStatus {
    if (status === 'done') {
      return 'success';
    }
    return status === 'running' && this.streaming() ? 'running' : 'error';
  }
}
