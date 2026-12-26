import { ChangeDetectionStrategy, Component, computed, input, model } from '@angular/core';
import { AiTraceComponent } from '../shared/ai-trace.component';

/** Streamed agent thinking: opens while running, closes when done. */
@Component({
  selector: 'app-ai-reasoning',
  standalone: true,
  imports: [AiTraceComponent],
  template: `
    <app-ai-trace
      [title]="title()"
      [description]="duration() ? 'for ' + duration() : ''"
      [status]="running() ? 'running' : 'success'"
      [collapsible]="text().length > 0"
      [running]="running()"
      [defaultOpen]="defaultOpen()"
      [(open)]="open"
    >
      <div class="whitespace-pre-wrap">{{ text() }}</div>
    </app-ai-trace>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiReasoningComponent {
  readonly text = input('');
  readonly running = input(false);
  readonly duration = input<string | undefined>(undefined);
  readonly defaultOpen = input(false);
  readonly open = model<boolean | undefined>(undefined);

  readonly title = computed(() => (this.running() ? 'Thinking' : 'Thought'));
}
