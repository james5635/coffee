import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { ProgressBarModule } from '@openng/optimus-ui/progressbar';
import { formatTokens } from '../shared/ai-format';
import { AiHoverCardComponent } from '../shared/ai-hover-card.component';
import type { AiUsage } from '../shared/ai-types';

/** Context window usage shown in a hover card with a progress bar. */
@Component({
  selector: 'app-ai-context',
  standalone: true,
  imports: [AiHoverCardComponent, ProgressBarModule],
  template: `
    <app-ai-hover-card
      [label]="percent() + '% context'"
      [ariaLabel]="'Context used: ' + percent() + '%'"
      [openDelay]="10"
      [closeDelay]="100"
    >
      <div class="flex items-center justify-between gap-3 font-medium">
        <span>Context</span>
        <span class="text-surface-500 dark:text-surface-400">
          {{ formatTokens(total()) }} / {{ formatTokens(usage().limit) }}
        </span>
      </div>
      <p-progressbar
        [value]="percent()"
        [showValue]="false"
        [attr.aria-label]="'Context used: ' + percent() + '%'"
      />
      <div class="flex flex-col gap-1">
        <div class="flex justify-between gap-3">
          <span class="text-surface-500 dark:text-surface-400">Input</span>
          <span>{{ formatTokens(usage().input) }}</span>
        </div>
        <div class="flex justify-between gap-3">
          <span class="text-surface-500 dark:text-surface-400">Output</span>
          <span>{{ formatTokens(usage().output) }}</span>
        </div>
        @if (usage().reasoning) {
          <div class="flex justify-between gap-3">
            <span class="text-surface-500 dark:text-surface-400">Reasoning</span>
            <span>{{ formatTokens(usage().reasoning ?? 0) }}</span>
          </div>
        }
      </div>
    </app-ai-hover-card>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiContextComponent {
  readonly usage = input.required<AiUsage>();
  readonly total = computed(
    () => this.usage().input + this.usage().output + (this.usage().reasoning ?? 0),
  );
  readonly percent = computed(() =>
    this.usage().limit > 0
      ? Math.min(100, Math.round((this.total() / this.usage().limit) * 100))
      : 0,
  );
  readonly formatTokens = formatTokens;
}
