import { ChangeDetectionStrategy, Component, computed, input, model } from '@angular/core';
import { TagModule } from '@openng/optimus-ui/tag';
import { AiToolComponent } from '../tool/ai-tool.component';
import { AiTraceComponent } from '../shared/ai-trace.component';
import type { AiStatus, AiSubagentRun } from '../shared/ai-types';

/** Delegated agent run with nested tool calls and final report. */
@Component({
  selector: 'app-ai-subagent',
  standalone: true,
  imports: [AiTraceComponent, AiToolComponent, TagModule],
  template: `
    <app-ai-trace
      [title]="title()"
      [status]="status()"
      [description]="run().duration ?? ''"
      [collapsible]="run().parts.length > 0"
      [defaultOpen]="true"
      [(open)]="open"
    >
      <div class="flex flex-col gap-3">
        @if (run().model || run().tools?.length) {
          <div class="flex flex-wrap gap-1.5">
            @if (run().model) {
              <p-tag [value]="run().model ?? ''" severity="secondary" />
            }
            @for (tool of run().tools ?? []; track tool) {
              <p-tag [value]="tool" severity="secondary" />
            }
          </div>
        }
        <p>{{ run().task }}</p>
        <div class="flex flex-col gap-1">
          @for (part of run().parts; track $index) {
            @if (part.type === 'tool') {
              <app-ai-tool [part]="part.tool" [streaming]="running()" />
            }
          }
        </div>
        @if (report()) {
          <p>{{ report() }}</p>
        }
      </div>
    </app-ai-trace>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiSubagentComponent {
  readonly run = input.required<AiSubagentRun>();
  readonly streaming = input(false);
  readonly open = model<boolean | undefined>(undefined);

  readonly done = computed(
    () => this.run().state === 'output-available' && !this.run().preliminary,
  );
  readonly running = computed(
    () => !this.done() && this.run().state !== 'output-error' && this.streaming(),
  );
  readonly status = computed<AiStatus>(() =>
    this.done() ? 'success' : this.running() ? 'running' : 'error',
  );
  readonly title = computed(() => {
    const verb = this.done() ? 'Ran' : this.running() ? 'Running' : 'Failed to run';
    return `${verb} ${this.run().name}`;
  });
  readonly report = computed(() =>
    this.run()
      .parts.filter((part) => part.type === 'text')
      .map((part) => (part.type === 'text' ? part.text : ''))
      .join(''),
  );
}
