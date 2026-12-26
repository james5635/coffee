import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { hostname } from '../shared/ai-format';
import { AiHoverCardComponent } from '../shared/ai-hover-card.component';
import type { AiSource } from '../shared/ai-types';

/** In-sentence source badge that opens on hover or keyboard focus. */
@Component({
  selector: 'app-ai-inline-citation',
  standalone: true,
  imports: [AiHoverCardComponent],
  template: `
    <app-ai-hover-card
      [label]="host()"
      [ariaLabel]="'Source: ' + (source().title || host())"
      [openDelay]="openDelay()"
      [closeDelay]="closeDelay()"
      severity="secondary"
    >
      <div class="font-medium">{{ source().title || host() }}</div>
      @if (source().description) {
        <p class="text-surface-600 dark:text-surface-400">{{ source().description }}</p>
      }
      <a
        [href]="source().url"
        target="_blank"
        rel="noreferrer"
        class="text-xs text-primary underline underline-offset-4"
      >
        {{ host() }}<span class="sr-only"> (opens in a new tab)</span>
      </a>
    </app-ai-hover-card>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiInlineCitationComponent {
  readonly source = input.required<AiSource>();
  readonly openDelay = input(10);
  readonly closeDelay = input(100);
  readonly host = computed(() => hostname(this.source().url));
}
