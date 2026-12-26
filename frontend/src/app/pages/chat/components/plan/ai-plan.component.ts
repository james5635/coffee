import { ChangeDetectionStrategy, Component, computed, input, model } from '@angular/core';
import { AiTraceComponent } from '../shared/ai-trace.component';
import type { AiPlan, AiStatus } from '../shared/ai-types';

/** Known steps decided before work starts, with running/done/pending status. */
@Component({
  selector: 'app-ai-plan',
  standalone: true,
  imports: [AiTraceComponent],
  template: `
    <app-ai-trace
      icon="pi pi-directions"
      [title]="plan().title"
      [description]="done() + ' of ' + plan().steps.length + ' done'"
      [status]="summaryStatus()"
      [collapsible]="true"
      [defaultOpen]="true"
      [(open)]="open"
    >
      @if (plan().description) {
        <p class="mb-2">{{ plan().description }}</p>
      }
      <div class="flex flex-col gap-1">
        @for (step of plan().steps; track step.title) {
          <app-ai-trace
            [collapsible]="false"
            [title]="step.title"
            [icon]="stepIcon(step.status)"
            [status]="stepStatus(step.status)"
          />
        }
      </div>
    </app-ai-trace>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiPlanComponent {
  readonly plan = input.required<AiPlan>();
  readonly streaming = input(false);
  readonly open = model<boolean | undefined>(undefined);

  readonly done = computed(() => this.plan().steps.filter((s) => s.status === 'done').length);
  readonly summaryStatus = computed<AiStatus>(() =>
    this.streaming() && this.done() < this.plan().steps.length ? 'running' : 'success',
  );

  stepIcon(status: AiPlan['steps'][number]['status']): string {
    if (status === 'done') {
      return 'pi pi-check-circle';
    }
    return status === 'running' ? 'pi pi-circle-on' : 'pi pi-circle';
  }

  stepStatus(status: AiPlan['steps'][number]['status']): AiStatus {
    if (status === 'done') {
      return 'success';
    }
    if (status === 'running') {
      return this.streaming() ? 'running' : 'error';
    }
    return 'pending';
  }
}
