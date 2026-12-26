import { ChangeDetectionStrategy, Component, computed, input, model } from '@angular/core';
import { AiCodeBlockComponent } from '../shared/ai-code-block.component';
import { AiTraceComponent } from '../shared/ai-trace.component';
import type { AiStatus } from '../shared/ai-types';

/** Command with streamed output, exit code status and collapsible code block. */
@Component({
  selector: 'app-ai-terminal',
  standalone: true,
  imports: [AiTraceComponent, AiCodeBlockComponent],
  template: `
    <app-ai-trace
      icon="pi pi-code"
      [title]="title()"
      [status]="status()"
      [collapsible]="true"
      [running]="running()"
      [defaultOpen]="defaultOpen() || (running() && output().length > 0)"
      [(open)]="open"
    >
      <app-ai-code-block [code]="errorText() || output()" [wrap]="true" />
    </app-ai-trace>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiTerminalComponent {
  readonly command = input.required<string>();
  readonly output = input('');
  readonly exitCode = input<number | undefined>(undefined);
  readonly running = input(false);
  readonly errorText = input('');
  readonly defaultOpen = input(false);
  readonly open = model<boolean | undefined>(undefined);

  readonly failed = computed(
    () => !!this.errorText() || (this.exitCode() !== undefined && this.exitCode() !== 0),
  );
  readonly status = computed<AiStatus>(() =>
    this.running() ? 'running' : this.failed() ? 'error' : 'success',
  );
  readonly title = computed(() => {
    if (this.running()) {
      return `Running ${this.command()}`;
    }
    if (this.exitCode() !== undefined && this.exitCode() !== 0) {
      return `${this.command()} exited with code ${this.exitCode()}`;
    }
    return this.failed() ? `Failed to run ${this.command()}` : `Ran ${this.command()}`;
  });
}
