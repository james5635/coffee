import { ChangeDetectionStrategy, Component, computed, input, model } from '@angular/core';
import { TagModule } from '@openng/optimus-ui/tag';
import { toolStatus } from '../shared/ai-format';
import { AiCodeBlockComponent } from '../shared/ai-code-block.component';
import { AiTraceComponent } from '../shared/ai-trace.component';
import type { AiStatus, AiToolPart } from '../shared/ai-types';

/** Summary line that expands into the steps an agent took. */
@Component({
  selector: 'app-ai-chain-of-thought',
  standalone: true,
  imports: [AiTraceComponent, AiCodeBlockComponent, TagModule],
  template: `
    <app-ai-trace
      [title]="title()"
      [status]="summaryStatus()"
      [collapsible]="true"
      [running]="running()"
      [(open)]="open"
    >
      <div class="flex flex-col gap-2">
        @for (step of steps(); track step.id) {
          <app-ai-trace
            [title]="stepTitle(step)"
            [status]="stepStatus(step)"
            [collapsible]="!!stepDetail(step)"
            icon="pi pi-circle"
          >
            @switch (stepDetail(step)) {
              @case ('error') {
                <app-ai-code-block [code]="step.errorText ?? ''" [destructive]="true" [wrap]="true" />
              }
              @case ('log') {
                <app-ai-code-block [code]="step.output?.log ?? step.output?.stdout ?? ''" [wrap]="true" />
              }
              @case ('links') {
                <div class="flex flex-col gap-1">
                  @for (result of step.output?.results ?? []; track result.url) {
                    <a
                      [href]="result.url"
                      target="_blank"
                      rel="noreferrer"
                      class="text-primary hover:underline"
                    >
                      {{ result.title ?? result.url }}<span class="sr-only"> (opens in a new tab)</span>
                    </a>
                  }
                </div>
              }
              @case ('files') {
                <div class="flex flex-wrap gap-1.5">
                  @for (file of step.output?.files ?? []; track file) {
                    <p-tag [value]="file" severity="secondary" />
                  }
                </div>
              }
            }
          </app-ai-trace>
        }
      </div>
    </app-ai-trace>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiChainOfThoughtComponent {
  readonly steps = input.required<AiToolPart[]>();
  readonly streaming = input(false);
  readonly answering = input(false);
  readonly open = model<boolean | undefined>(undefined);

  readonly running = computed(() => this.streaming() && !this.answering());
  readonly failed = computed(
    () => this.steps().filter((step) => toolStatus(step, this.streaming()) === 'error').length,
  );
  readonly summaryStatus = computed<AiStatus>(() =>
    this.running() ? 'running' : this.failed() > 0 ? 'error' : 'success',
  );
  readonly title = computed(() =>
    this.running()
      ? 'Researching'
      : `Researched in ${this.steps().length} steps${this.failed() > 0 ? `, ${this.failed()} failed` : ''}`,
  );

  stepStatus(step: AiToolPart): AiStatus {
    return toolStatus(step, this.streaming());
  }

  stepTitle(step: AiToolPart): string {
    const status = this.stepStatus(step);
    const verb = status === 'running' ? 'Running' : status === 'error' ? 'Failed to' : 'Done:';
    return `${verb} ${step.label}${step.input?.query ?? step.input?.deployment ? ' ' + (step.input.query ?? step.input.deployment) : ''}`;
  }

  stepDetail(step: AiToolPart): 'error' | 'log' | 'links' | 'files' | null {
    if (step.state === 'output-error') {
      return 'error';
    }
    if (step.output?.log || step.output?.stdout) {
      return 'log';
    }
    if (step.output?.results?.length) {
      return 'links';
    }
    if (step.output?.files?.length) {
      return 'files';
    }
    return null;
  }
}
