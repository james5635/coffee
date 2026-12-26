import { ChangeDetectionStrategy, Component, computed, input, model } from '@angular/core';
import { parseStackFrames } from '../shared/ai-format';
import { AiTraceComponent } from '../shared/ai-trace.component';

/** Failed tool call with app frames first and framework frames folded away. */
@Component({
  selector: 'app-ai-stack-trace',
  standalone: true,
  imports: [AiTraceComponent],
  template: `
    <app-ai-trace
      icon="pi pi-times-circle"
      status="error"
      [title]="'Failed: ' + stack().error"
      [collapsible]="true"
      [defaultOpen]="defaultOpen()"
      [(open)]="open"
    >
      <div class="flex flex-col gap-2">
        <p class="font-mono text-xs text-surface-600 dark:text-surface-400">{{ stack().error }}</p>
        <div class="flex flex-col gap-1">
          @for (frame of stack().appFrames; track frame.raw) {
            <a
              [href]="'#' + (frame.file ?? '') + ':' + (frame.lineNumber ?? '')"
              class="inline-flex items-center gap-2 text-xs text-surface-900 hover:underline dark:text-surface-0"
            >
              <i class="pi pi-file" aria-hidden="true"></i>
              <span>{{ frame.name }} in {{ frame.file }}:{{ frame.lineNumber }}</span>
            </a>
          }
        </div>
        @if (stack().internalFrames.length > 0) {
          <app-ai-trace
            icon="pi pi-objects-column"
            [title]="stack().internalFrames.length + ' framework frames'"
            [collapsible]="true"
          >
            <ol class="flex flex-col gap-1 overflow-x-auto font-mono text-xs text-surface-500 dark:text-surface-400">
              @for (frame of stack().internalFrames; track frame.raw) {
                <li class="whitespace-nowrap">{{ frame.raw }}</li>
              }
            </ol>
          </app-ai-trace>
        }
      </div>
    </app-ai-trace>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiStackTraceComponent {
  readonly trace = input.required<string>();
  readonly defaultOpen = input(true);
  readonly open = model<boolean | undefined>(undefined);

  readonly stack = computed(() => parseStackFrames(this.trace()));
}
